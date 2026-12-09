package settings

import (
	"encoding/json"
	"errors"
	"log"
	"lugano/internal/platform/auth"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct {
	Pool          *pgxpool.Pool
	StripeActivo  bool
	WebhookActivo bool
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
	mux.HandleFunc("GET /api/configuracion", func(w http.ResponseWriter, r *http.Request) {
		cfg, err := ReadPublicConfig(r.Context(), a.Pool)
		reply(w, cfg, err, 200)
	})

	mux.HandleFunc("GET /api/admin/configuracion", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		cfg, err := ReadAdminConfig(r.Context(), a.Pool, a.StripeActivo, a.WebhookActivo)
		if err != nil {
			reply(w, nil, err, 500)
			return
		}
		tables, err := ListTables(r.Context(), a.Pool)
		if err != nil {
			reply(w, nil, err, 500)
			return
		}
		users, err := ListUsers(r.Context(), a.Pool)
		if err != nil {
			reply(w, nil, err, 500)
			return
		}
		audit, err := ListAudit(r.Context(), a.Pool)
		if err != nil {
			reply(w, nil, err, 500)
			return
		}
		reply(w, map[string]any{
			"config":    cfg,
			"mesas":     tables,
			"usuarios":  users,
			"auditoria": audit,
		}, nil, 200)
	}))

	mux.HandleFunc("PUT /api/admin/configuracion", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in ConfigInput
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		cfg, err := UpdateConfig(r.Context(), a.Pool, actor, in)
		cfg.StripeActivo = a.StripeActivo
		cfg.WebhookActivo = a.WebhookActivo
		reply(w, cfg, err, 200)
	}))

	mux.HandleFunc("POST /api/admin/mesas", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in Table
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		t, err := AddTable(r.Context(), a.Pool, actor, in.ID, in.Zona)
		reply(w, t, err, 201)
	}))

	mux.HandleFunc("PUT /api/admin/mesas/{id}", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > 200 {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		var in struct {
			Zona string `json:"zona"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		t, err := UpdateTableZone(r.Context(), a.Pool, actor, int16(id), in.Zona)
		reply(w, t, err, 200)
	}))

	mux.HandleFunc("DELETE /api/admin/mesas/{id}", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > 200 {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		err = DeleteTable(r.Context(), a.Pool, actor, int16(id))
		reply(w, map[string]bool{"ok": true}, err, 200)
	}))

	mux.HandleFunc("POST /api/admin/usuarios", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in UserCreateInput
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		u, err := CreateUser(r.Context(), a.Pool, actor, in)
		reply(w, u, err, 201)
	}))

	mux.HandleFunc("PUT /api/admin/usuarios/{id}", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		var in UserUpdateInput
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
			reply(w, nil, ErrInvalid, 400)
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		u, err := UpdateUser(r.Context(), a.Pool, actor, id, in)
		reply(w, u, err, 200)
	}))
}
