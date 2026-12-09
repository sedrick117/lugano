package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"lugano/internal/platform/auth"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var sessionID = regexp.MustCompile("^cs_test_[a-zA-Z0-9]+$")

func validSignature(secret string, body []byte, header string) bool {
	if secret == "" {
		return false
	}
	var timestamp string
	var signatures []string
	for _, part := range strings.Split(header, ",") {
		k, v, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch k {
		case "t":
			timestamp = v
		case "v1":
			signatures = append(signatures, v)
		}
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || time.Since(time.Unix(ts, 0)).Abs() > 5*time.Minute {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	for _, v := range signatures {
		sig, err := hex.DecodeString(v)
		if err == nil && hmac.Equal(sig, mac.Sum(nil)) {
			return true
		}
	}
	return false
}
func reply(w http.ResponseWriter, v any, e error) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if e != nil {
		code := 502
		msg := "No se pudo consultar el pago. Intenta nuevamente."
		switch {
		case errors.Is(e, ErrInvalid):
			code = 400
			msg = e.Error()
		case errors.Is(e, ErrSetup):
			code = 503
			msg = e.Error()
		case errors.Is(e, ErrClosed), errors.Is(e, ErrConflict):
			code = 409
			msg = e.Error()
		case errors.Is(e, ErrUnknown), errors.Is(e, pgx.ErrNoRows):
			code = 404
			msg = ErrUnknown.Error()
		default:
			log.Print(e)
		}
		w.WriteHeader(code)
		v = map[string]string{"error": msg}
	}
	json.NewEncoder(w).Encode(v)
}
func (s Service) Routes(m *http.ServeMux, r Repo, secret string) {
	m.HandleFunc("GET /api/pagos/configuracion", func(w http.ResponseWriter, req *http.Request) {
		reply(w, map[string]bool{"activo": s.Gateway != nil}, nil)
	})
	m.HandleFunc("POST /api/pagos/webhook", func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 1<<20))
		if err != nil || !validSignature(secret, body, req.Header.Get("Stripe-Signature")) {
			http.Error(w, "Firma inválida", 401)
			return
		}
		var event struct {
			ID       string
			Type     string
			Livemode bool
			Data     struct {
				Object struct {
					ID     string
					Intent string `json:"payment_intent"`
				}
			}
		}
		if json.Unmarshal(body, &event) != nil {
			http.Error(w, "Evento inválido", 400)
			return
		}
		if event.Livemode {
			return
		}
		if seen, err := r.HasProcessedEvent(req.Context(), event.ID); err == nil && seen {
			reply(w, true, nil)
			return
		}
		id := event.Data.Object.ID
		switch event.Type {
		case "checkout.session.completed", "checkout.session.expired", "checkout.session.async_payment_failed":
		case "payment_intent.payment_failed":
			finder, ok := s.Gateway.(interface {
				SessionForIntent(context.Context, string) (string, error)
			})
			if !ok {
				reply(w, nil, ErrSetup)
				return
			}
			id, err = finder.SessionForIntent(req.Context(), event.Data.Object.ID)
			if err != nil {
				reply(w, nil, err)
				return
			}
		case "charge.refunded", "charge.dispute.created", "charge.dispute.closed":
			finder, ok := s.Gateway.(interface {
				SessionForIntent(context.Context, string) (string, error)
			})
			if !ok {
				reply(w, nil, ErrSetup)
				return
			}
			id, err = finder.SessionForIntent(req.Context(), event.Data.Object.Intent)
			if err != nil {
				reply(w, nil, err)
				return
			}
		default:
			return
		}
		if !sessionID.MatchString(id) {
			return
		}
		err = s.Sync(req.Context(), id, "")
		if err == nil || errors.Is(err, ErrUnknown) {
			_ = r.MarkProcessedEvent(req.Context(), event.ID, event.Type)
		}
		if errors.Is(err, ErrUnknown) {
			w.WriteHeader(200)
			return
		}
		reply(w, true, err)
	})
	m.HandleFunc("POST /api/pagos/{folio}/checkout", func(w http.ResponseWriter, req *http.Request) {
		f := req.PathValue("folio")
		if !uuidRe.MatchString(f) {
			reply(w, nil, ErrUnknown)
			return
		}
		link, err := s.Start(req.Context(), f)
		reply(w, map[string]string{"url": link}, err)
	})
	m.HandleFunc("POST /api/pagos/{folio}/demo", func(w http.ResponseWriter, req *http.Request) {
		f := req.PathValue("folio")
		if !uuidRe.MatchString(f) {
			reply(w, nil, ErrUnknown)
			return
		}
		id, err := r.DemoPayment(req.Context(), f)
		if err == nil && s.Notify != nil {
			s.Notify()
		}
		reply(w, map[string]string{"id": id}, err)
	})
	m.HandleFunc("POST /api/pagos/{folio}/verificar/{id}", func(w http.ResponseWriter, req *http.Request) {
		id, f := req.PathValue("id"), req.PathValue("folio")
		if !sessionID.MatchString(id) || !uuidRe.MatchString(f) {
			reply(w, nil, ErrUnknown)
			return
		}
		reply(w, true, s.Sync(req.Context(), id, f))
	})
	m.HandleFunc("GET /api/comprobantes/{folio}", func(w http.ResponseWriter, req *http.Request) {
		f := req.PathValue("folio")
		if !uuidRe.MatchString(f) {
			reply(w, nil, ErrUnknown)
			return
		}
		var name, phone, status, occasion, notes, zone string
		var start, expires time.Time
		var arrived *time.Time
		var guests, unit int
		var tables []int16
		var demo bool
		var waStatus, waError string
		err := r.Pool.QueryRow(req.Context(), `SELECT guest_name,coalesce(phone,''),CASE WHEN status='apartado' AND expires_at<=now() THEN 'vencido' ELSE status END,starts_at,expires_at,guests,unit_price_mxn,table_ids,coalesce(occasion,''),coalesce(notes,''),arrived_at,
 coalesce((SELECT string_agg(DISTINCT t.zone, ' · ') FROM dining_tables t WHERE t.id=ANY(reservations.table_ids)),''),
 coalesce((SELECT demo_payments FROM service_config WHERE singleton),false),
 coalesce((SELECT wn.status FROM whatsapp_notifications wn WHERE wn.folio=reservations.folio AND wn.kind='client_confirmation' ORDER BY wn.id DESC LIMIT 1),''),
 coalesce((SELECT wn.error_message FROM whatsapp_notifications wn WHERE wn.folio=reservations.folio AND wn.kind='client_confirmation' ORDER BY wn.id DESC LIMIT 1),'')
 FROM reservations WHERE folio=$1`, f).Scan(&name, &phone, &status, &start, &expires, &guests, &unit, &tables, &occasion, &notes, &arrived, &zone, &demo, &waStatus, &waError)
		// Al cliente solo se le explica el caso que puede resolver: un número sin WhatsApp.
		if waStatus == "failed" && !strings.Contains(waError, "no tiene WhatsApp") {
			waError = ""
		}
		reply(w, map[string]any{"whatsapp": waStatus, "whatsappError": waError, "folio": f, "nombre": name, "telefono": phone, "estado": status, "inicio": start, "vence": expires, "personas": guests, "mesas": tables, "zona": zone, "tarifa": unit, "total": unit * len(tables), "ocasion": occasion, "notas": notes, "llegada": arrived, "checkout": s.Gateway != nil, "demo": demo}, err)
	})
}

func (s Service) AdminRoutes(m *http.ServeMux, admin *auth.Admin, r Repo) {
	m.HandleFunc("POST /api/admin/pagos/{folio}/manual", admin.RequireManualPayment(func(w http.ResponseWriter, req *http.Request) {
		f := req.PathValue("folio")
		if !uuidRe.MatchString(f) {
			reply(w, nil, ErrUnknown)
			return
		}
		var in struct {
			Metodo     string `json:"metodo"`
			Referencia string `json:"referencia"`
		}
		if req.Body != nil {
			_ = json.NewDecoder(http.MaxBytesReader(w, req.Body, 2048)).Decode(&in)
		}
		actor, _ := auth.UserFromContext(req.Context())
		payID, err := r.ManualPayment(req.Context(), actor, f, in.Metodo, in.Referencia)
		if err == nil && s.Notify != nil {
			s.Notify()
		}
		reply(w, map[string]string{"id": payID}, err)
	}))

	m.HandleFunc("POST /api/admin/pagos/{id}/reembolso", admin.RequireOwner(func(w http.ResponseWriter, req *http.Request) {
		id := req.PathValue("id")
		if id == "" {
			reply(w, nil, ErrUnknown)
			return
		}
		var refundFn func(context.Context, string) error
		if refunder, ok := s.Gateway.(interface{ Refund(context.Context, string) error }); ok {
			refundFn = refunder.Refund
		}
		actor, _ := auth.UserFromContext(req.Context())
		err := r.RefundPayment(req.Context(), actor, id, refundFn)
		reply(w, map[string]bool{"ok": true}, err)
	}))
}
