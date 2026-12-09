package events

import (
	"encoding/json"
	"errors"
	"log"
	"lugano/internal/platform/auth"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct {
	Pool *pgxpool.Pool
	Zone *time.Location
	Now  func() time.Time
}

func reply(w http.ResponseWriter, v any, err error, status int) {
	if err != nil {
		msg := "No se pudo completar la operación."
		switch {
		case errors.Is(err, ErrInvalid):
			status = 400
			msg = err.Error()
		case errors.Is(err, ErrNotFound):
			status = 404
			msg = err.Error()
		case errors.Is(err, ErrConflict):
			status = 409
			msg = err.Error()
		default:
			status = 500
			log.Print(err)
		}
		v = map[string]string{"error": msg}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (a API) Routes(mux *http.ServeMux, admin *auth.Admin) {
	mux.HandleFunc("GET /api/eventos", func(w http.ResponseWriter, r *http.Request) {
		list, err := ListPublished(r.Context(), a.Pool)
		reply(w, list, err, 200)
	})

	mux.HandleFunc("GET /api/admin/eventos", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		evs, err := ListAll(r.Context(), a.Pool)
		if err != nil {
			reply(w, nil, err, 500)
			return
		}
		blocks, err := ListBlocks(r.Context(), a.Pool)
		if err != nil {
			reply(w, nil, err, 500)
			return
		}
		reply(w, map[string]any{"eventos": evs, "bloqueos": blocks}, nil, 200)
	}))

	mux.HandleFunc("POST /api/admin/eventos", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in EventInput
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		ev, err := CreateEvent(r.Context(), a.Pool, actor, in)
		reply(w, ev, err, 201)
	}))

	mux.HandleFunc("PUT /api/admin/eventos/{id}", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in EventInput
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		ev, err := UpdateEvent(r.Context(), a.Pool, actor, r.PathValue("id"), in)
		reply(w, ev, err, 200)
	}))

	mux.HandleFunc("PATCH /api/admin/eventos/{id}/publicar", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Published bool `json:"published"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		err := SetPublished(r.Context(), a.Pool, actor, r.PathValue("id"), in.Published)
		reply(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("DELETE /api/admin/eventos/{id}", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := auth.UserFromContext(r.Context())
		err := DeleteEvent(r.Context(), a.Pool, actor, r.PathValue("id"))
		reply(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("POST /api/admin/bloqueos", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in BlockInput
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		b, err := CreateBlock(r.Context(), a.Pool, a.Zone, a.Now, actor, in)
		reply(w, b, err, 201)
	}))

	mux.HandleFunc("DELETE /api/admin/bloqueos/{id}", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := auth.UserFromContext(r.Context())
		err := DeleteBlock(r.Context(), a.Pool, actor, r.PathValue("id"))
		reply(w, map[string]bool{"ok": true}, err, 200)
	}))
}
