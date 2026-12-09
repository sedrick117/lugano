package reservations

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"lugano/internal/platform/auth"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

func (s Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/horarios", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		n, _ := strconv.Atoi(q.Get("personas"))
		v, err := s.Availability(r.Context(), q.Get("fecha"), n)
		respond(w, v, err, 200)
	})
	mux.HandleFunc("GET /api/salon", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		n, _ := strconv.Atoi(q.Get("personas"))
		v, err := s.Floor(r.Context(), q.Get("fecha"), q.Get("hora"), n)
		respond(w, v, err, 200)
	})
	mux.HandleFunc("POST /api/apartados", func(w http.ResponseWriter, r *http.Request) {
		var in Input
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
			respond(w, nil, ErrInvalid, 400)
			return
		}
		v, err := s.Create(r.Context(), in)
		respond(w, v, err, 201)
	})
}

func (s Service) AdminRoutes(mux *http.ServeMux, admin *auth.Admin, pool *pgxpool.Pool, closer func(context.Context, string) error) {
	mux.HandleFunc("POST /api/admin/reservaciones", admin.Guard(func(w http.ResponseWriter, r *http.Request) {
		var in AdminInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in); err != nil {
			respond(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		v, err := s.AdminCreate(r.Context(), pool, actor, in)
		if err == nil && in.CobroManual {
			s.wake()
		}
		respond(w, v, err, 201)
	}))

	mux.HandleFunc("POST /api/admin/reservaciones/{folio}/llegada", admin.Guard(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := auth.UserFromContext(r.Context())
		err := s.MarkArrival(r.Context(), pool, actor, r.PathValue("folio"))
		respond(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("PATCH /api/admin/reservaciones/{folio}/mesas", admin.Guard(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Tables []int16 `json:"mesas"`
			Notify *bool   `json:"avisarCliente"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in); err != nil {
			respond(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		err := s.ChangeTables(r.Context(), pool, actor, r.PathValue("folio"), in.Tables, in.Notify == nil || *in.Notify)
		if err == nil {
			s.wake()
		}
		respond(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("PATCH /api/admin/reservaciones/{folio}/reprogramar", admin.Guard(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Day    string  `json:"fecha"`
			Hour   string  `json:"hora"`
			Tables []int16 `json:"mesas"`
			Notify *bool   `json:"avisarCliente"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in); err != nil {
			respond(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		err := s.Reschedule(r.Context(), pool, actor, r.PathValue("folio"), in.Day, in.Hour, in.Tables, in.Notify == nil || *in.Notify)
		if err == nil {
			s.wake()
		}
		respond(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("PATCH /api/admin/reservaciones/{folio}", admin.Guard(func(w http.ResponseWriter, r *http.Request) {
		var in EditInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
			respond(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		err := s.Edit(r.Context(), pool, actor, r.PathValue("folio"), in)
		respond(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("DELETE /api/admin/reservaciones/{folio}", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := auth.UserFromContext(r.Context())
		err := s.Delete(r.Context(), pool, actor, r.PathValue("folio"))
		respond(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("POST /api/admin/entrada", admin.Guard(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code  string `json:"codigo"`
			Force bool   `json:"forzar"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in); err != nil {
			respond(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		v, err := s.CheckIn(r.Context(), pool, actor, in.Code, in.Force)
		respond(w, v, err, 200)
	}))

	mux.HandleFunc("POST /api/admin/reservaciones/{folio}/cancelar", admin.Guard(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := auth.UserFromContext(r.Context())
		err := s.Cancel(r.Context(), pool, actor, r.PathValue("folio"), closer)
		respond(w, map[string]bool{"ok": true}, err, 200)
	}))
}

func respond(w http.ResponseWriter, v any, err error, status int) {
	if err != nil {
		var msg string
		switch {
		case errors.Is(err, ErrInvalid), errors.Is(err, ErrPhone), errors.Is(err, ErrTablesChange), errors.Is(err, ErrNotEnoughSeats):
			status = 400
			msg = err.Error()
		case errors.Is(err, ErrForbidden):
			status = 403
			msg = err.Error()
		case errors.Is(err, ErrNotFound):
			status = 404
			msg = err.Error()
		case errors.Is(err, ErrFull), errors.Is(err, ErrConflict):
			status = 409
			msg = err.Error()
		default:
			status = 500
			msg = "No se pudo completar la solicitud."
			log.Print(err)
		}
		v = map[string]string{"error": msg}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
