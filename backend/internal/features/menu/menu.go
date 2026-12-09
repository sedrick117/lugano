// Package menu publica la carta del restaurante y deja al dueño editarla.
package menu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"lugano/internal/platform/auth"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Item struct {
	ID          int    `json:"id"`
	Category    string `json:"categoria"`
	Name        string `json:"nombre"`
	Description string `json:"descripcion"`
	Price       *int   `json:"precio"`
	Active      bool   `json:"activo"`
}

var ErrInvalid = errors.New("Revisa la carta: cada platillo necesita categoría y nombre, y el precio debe ser mayor a cero.")

// Validate limpia la carta recibida del panel.
func Validate(items []Item) ([]Item, error) {
	if len(items) > 200 {
		return nil, ErrInvalid
	}
	out := make([]Item, 0, len(items))
	for _, it := range items {
		it.Category = strings.TrimSpace(it.Category)
		it.Name = strings.TrimSpace(it.Name)
		it.Description = strings.TrimSpace(it.Description)
		if it.Category == "" && it.Name == "" {
			continue
		}
		if it.Category == "" || it.Name == "" || utf8.RuneCountInString(it.Category) > 60 ||
			utf8.RuneCountInString(it.Name) > 80 || utf8.RuneCountInString(it.Description) > 240 ||
			(it.Price != nil && (*it.Price <= 0 || *it.Price > 100000)) {
			return nil, ErrInvalid
		}
		out = append(out, it)
	}
	return out, nil
}

type API struct{ Pool *pgxpool.Pool }

func (a API) list(ctx context.Context, onlyActive bool) ([]Item, error) {
	rows, err := a.Pool.Query(ctx, `SELECT id, category, name, description, price_mxn, active FROM menu_items
		WHERE active OR NOT $1 ORDER BY position, id`, onlyActive)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Item, error) {
		var it Item
		err := row.Scan(&it.ID, &it.Category, &it.Name, &it.Description, &it.Price, &it.Active)
		return it, err
	})
}

func (a API) replace(ctx context.Context, actor string, items []Item) error {
	return pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM menu_items`); err != nil {
			return err
		}
		order := map[string]int{}
		for i, it := range items {
			if _, ok := order[it.Category]; !ok {
				order[it.Category] = len(order)
			}
			pos := order[it.Category]*1000 + i
			if _, err := tx.Exec(ctx, `INSERT INTO menu_items(category, name, description, price_mxn, position, active) VALUES($1,$2,$3,$4,$5,$6)`,
				it.Category, it.Name, it.Description, it.Price, pos, it.Active); err != nil {
				return err
			}
		}
		return auth.LogOperation(ctx, tx, actor, "editar_carta", "menu", fmt.Sprintf("%d platillos", len(items)))
	})
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (a API) Routes(mux *http.ServeMux, admin *auth.Admin) {
	mux.HandleFunc("GET /api/carta", func(w http.ResponseWriter, r *http.Request) {
		items, err := a.list(r.Context(), true)
		if err != nil {
			reply(w, 500, map[string]string{"error": "No se pudo cargar la carta."})
			return
		}
		reply(w, 200, map[string]any{"items": items})
	})
	mux.HandleFunc("GET /api/admin/carta", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		items, err := a.list(r.Context(), false)
		if err != nil {
			reply(w, 500, map[string]string{"error": "No se pudo cargar la carta."})
			return
		}
		reply(w, 200, map[string]any{"items": items})
	}))
	mux.HandleFunc("PUT /api/admin/carta", admin.RequireOwner(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Items []Item `json:"items"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&in) != nil {
			reply(w, 400, map[string]string{"error": ErrInvalid.Error()})
			return
		}
		items, err := Validate(in.Items)
		if err != nil {
			reply(w, 400, map[string]string{"error": err.Error()})
			return
		}
		actor, _ := auth.UserFromContext(r.Context())
		if err := a.replace(r.Context(), actor.Usuario, items); err != nil {
			reply(w, 500, map[string]string{"error": "No se pudo guardar la carta."})
			return
		}
		reply(w, 200, map[string]any{"ok": true})
	}))
}
