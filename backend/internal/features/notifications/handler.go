package notifications

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"lugano/internal/platform/auth"
)

// API expone el estado del bot, su configuración y la bitácora de envíos.
type API struct {
	Store    Store
	Settings SettingsStore
	Sender   Sender
	Linker   Linker
	Wake     func()
	// Fallback es el número de .env que recibe avisos si no hay destinatarios guardados.
	Fallback string
}

var phoneRe = regexp.MustCompile(`^\+[1-9][0-9]{9,14}$`)

var errPhone = errors.New("Escribe números de 10 dígitos (México) o con prefijo internacional, por ejemplo +52 618 123 4567.")

// NormalizePhone deja un teléfono como +52XXXXXXXXXX o +<país><número>.
func NormalizePhone(raw string) (string, error) {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, raw)
	switch {
	case len(digits) == 10:
		digits = "52" + digits
	case len(digits) == 13 && strings.HasPrefix(digits, "521"):
		digits = "52" + digits[3:]
	}
	p := "+" + digits
	if !phoneRe.MatchString(p) {
		return "", errPhone
	}
	return p, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

// Routes registra las rutas bajo /api/admin/whatsapp y /api/admin/notifications.
func (a API) Routes(mux *http.ServeMux, admin *auth.Admin) {
	mux.HandleFunc("GET /api/admin/notifications", admin.Guard(a.list))
	mux.HandleFunc("POST /api/admin/notifications/{id}/retry", admin.Guard(a.retry))
	mux.HandleFunc("GET /api/admin/whatsapp", admin.RequireOwner(a.overview))
	mux.HandleFunc("PUT /api/admin/whatsapp", admin.RequireOwner(a.save))
	mux.HandleFunc("POST /api/admin/whatsapp/vincular", admin.RequireOwner(a.pair))
	mux.HandleFunc("POST /api/admin/whatsapp/desvincular", admin.RequireOwner(a.logout))
	mux.HandleFunc("POST /api/admin/whatsapp/prueba", admin.RequireOwner(a.test))
}

func (a API) list(w http.ResponseWriter, r *http.Request) {
	items, err := a.Store.ListRecent(r.Context(), 60)
	if err != nil {
		fail(w, http.StatusInternalServerError, "No se pudieron consultar los envíos")
		return
	}
	if items == nil {
		items = []NotificationRecord{}
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (a API) overview(w http.ResponseWriter, r *http.Request) {
	settings, err := a.Settings.ReadSettings(r.Context())
	if err != nil {
		fail(w, 500, "No se pudo leer la configuración")
		return
	}
	if settings.Recipients == nil {
		settings.Recipients = []string{}
	}
	status, err := a.Linker.Status(r.Context())
	if err != nil {
		status = BotStatus{State: "sin_conexion"}
	}
	writeJSON(w, 200, map[string]any{"config": settings, "bot": status, "respaldo": a.Fallback})
}

func (a API) save(w http.ResponseWriter, r *http.Request) {
	var in Settings
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
		fail(w, 400, "Solicitud inválida")
		return
	}
	if len(in.Recipients) > 8 {
		fail(w, 400, "Agrega como máximo 8 números")
		return
	}
	seen := map[string]bool{}
	clean := []string{}
	for _, raw := range in.Recipients {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		p, err := NormalizePhone(raw)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		if !seen[p] {
			seen[p] = true
			clean = append(clean, p)
		}
	}
	in.Recipients = clean
	if strings.TrimSpace(in.BotPhone) != "" {
		p, err := NormalizePhone(in.BotPhone)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		in.BotPhone = p
	} else {
		in.BotPhone = ""
	}
	actor, _ := auth.UserFromContext(r.Context())
	if err := a.Settings.SaveSettings(r.Context(), actor.Usuario, in); err != nil {
		fail(w, 500, "No se pudo guardar")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "config": in})
}

// pair cambia el número del bot: desvincula la sesión actual y pide un código
// de 8 caracteres que se escribe en WhatsApp › Dispositivos vinculados.
func (a API) pair(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Phone string `json:"numero"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in) != nil {
		fail(w, 400, "Solicitud inválida")
		return
	}
	phone, err := NormalizePhone(in.Phone)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	code, err := a.Linker.Pair(r.Context(), phone)
	if err != nil {
		fail(w, http.StatusBadGateway, "El puente de WhatsApp no respondió: "+err.Error())
		return
	}
	if s, err := a.Settings.ReadSettings(r.Context()); err == nil {
		s.BotPhone = phone
		actor, _ := auth.UserFromContext(r.Context())
		_ = a.Settings.SaveSettings(r.Context(), actor.Usuario, s)
	}
	writeJSON(w, 200, map[string]any{"ok": true, "codigo": code, "numero": phone})
}

func (a API) logout(w http.ResponseWriter, r *http.Request) {
	if err := a.Linker.Logout(r.Context()); err != nil {
		fail(w, http.StatusBadGateway, "El puente de WhatsApp no respondió: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// test manda un mensaje de prueba a cada destinatario configurado (o al número indicado).
func (a API) test(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Phone string `json:"numero"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in)
	targets := []string{}
	if strings.TrimSpace(in.Phone) != "" {
		p, err := NormalizePhone(in.Phone)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		targets = append(targets, p)
	} else if s, err := a.Settings.ReadSettings(r.Context()); err == nil {
		targets = s.Recipients
	}
	if len(targets) == 0 && strings.TrimSpace(a.Fallback) != "" {
		targets = append(targets, strings.TrimSpace(a.Fallback))
	}
	if len(targets) == 0 {
		fail(w, 400, "Agrega al menos un número de dueño o recepción")
		return
	}
	type result struct {
		To    string `json:"numero"`
		OK    bool   `json:"ok"`
		Error string `json:"error,omitempty"`
	}
	out := []result{}
	for _, to := range targets {
		_, err := a.Sender.SendText(r.Context(), to, "Mensaje de prueba del bot de reservaciones de *Lugano*. Si lo recibes, los avisos de nuevas reservaciones llegarán a este número.")
		res := result{To: to, OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		out = append(out, res)
	}
	writeJSON(w, 200, map[string]any{"ok": true, "resultados": out})
}

func (a API) retry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(w, http.StatusBadRequest, "ID inválido")
		return
	}
	rec, err := a.Store.GetByID(r.Context(), id)
	if err != nil {
		fail(w, http.StatusNotFound, "Notificación no encontrada")
		return
	}
	if rec.Recipient == "" {
		fail(w, http.StatusBadRequest, "Este aviso no tenía número de destino. Agrega uno en WhatsApp › Destinatarios; las reservas nuevas ya lo usarán.")
		return
	}
	extID, sendErr := a.Sender.SendText(r.Context(), rec.Recipient, rec.MessageBody)
	if sendErr != nil {
		_ = a.Store.Finish(r.Context(), id, "failed", "", sendErr.Error())
		fail(w, http.StatusBadGateway, sendErr.Error())
		return
	}
	_ = a.Store.Finish(r.Context(), id, "sent", extID, "")
	writeJSON(w, 200, map[string]any{"ok": true, "externalId": extID})
}
