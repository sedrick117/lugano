package notifications

import (
	"encoding/json"
	"net/http"
	"strconv"

	"lugano/internal/platform/auth"
)

// API expone endpoints administrativos para consultar y reintentar envíos de WhatsApp.
type API struct {
	Store  Store
	Sender Sender
}

// Routes registra las rutas bajo /api/admin/notifications.
func (a API) Routes(mux *http.ServeMux, admin *auth.Admin) {
	mux.HandleFunc("GET /api/admin/notifications", admin.Guard(a.list))
	mux.HandleFunc("POST /api/admin/notifications/{id}/retry", admin.Guard(a.retry))
}

func (a API) list(w http.ResponseWriter, r *http.Request) {
	items, err := a.Store.ListRecent(r.Context(), 50)
	if err != nil {
		http.Error(w, "No se pudieron consultar las notificaciones", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
}

func (a API) retry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	rec, err := a.Store.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Notificación no encontrada", http.StatusNotFound)
		return
	}
	if rec.Recipient == "" {
		http.Error(w, "La notificación no tiene destinatario", http.StatusBadRequest)
		return
	}
	extID, sendErr := a.Sender.SendText(r.Context(), rec.Recipient, rec.MessageBody)
	if sendErr != nil {
		_ = a.Store.UpdateRetryResult(r.Context(), id, "failed", "", sendErr.Error())
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": sendErr.Error()})
		return
	}
	_ = a.Store.UpdateRetryResult(r.Context(), id, "sent", extID, "")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "externalId": extID})
}
