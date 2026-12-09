package main

import (
	"bytes"
	"context"
	"encoding/json"
	"lugano/internal/features/reservations"
	"lugano/internal/platform/auth"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestEndToEndHTTPWiringAndPermissions(t *testing.T) {
	url := os.Getenv("LUGANO_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requiere PostgreSQL local")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	for _, file := range []string{
		"00001_reservations.sql",
		"00002_checkout.sql",
		"00003_admin_users.sql",
		"00004_reservation_occasion.sql",
		"00005_stripe.sql",
		"00006_quotes.sql",
		"00007_operations.sql",
		"00008_settings_and_audit.sql",
		"00009_whatsapp_notifications.sql",
		"00010_demo_ticket_whatsapp.sql",
		"00011_floor_layout.sql",
	} {
		raw, err := os.ReadFile("../../internal/platform/db/migrations/" + file)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.Split(string(raw), "-- +goose Down")[0]
		up = strings.ReplaceAll(up, "CREATE TABLE IF NOT EXISTS", "CREATE TEMP TABLE")
		up = strings.ReplaceAll(up, "CREATE TABLE", "CREATE TEMP TABLE")
		if _, err = pool.Exec(ctx, up); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(file, "00011") {
			// Las pruebas usan el salón original de 6 mesas.
			if _, err = pool.Exec(ctx, "DELETE FROM dining_tables WHERE id > 6"); err != nil {
				t.Fatal(err)
			}
		}
	}

	zone, _ := time.LoadLocation("America/Mexico_City")
	mux := http.NewServeMux()
	resSvc := reservations.Service{Store: reservations.Repository{Pool: pool}, Zone: zone, Now: time.Now}

	admin := &auth.Admin{Pool: pool}
	seeded, err := admin.EnsureDefaultUsers(ctx)
	if err != nil || len(seeded) == 0 {
		t.Fatalf("EnsureDefaultUsers falló: %v", err)
	}
	modules(mux, pool, zone, resSvc)
	resSvc.Routes(mux)

	passwords := map[string]string{}
	for _, u := range seeded {
		passwords[u.Username] = u.Password
	}

	// 1. Public endpoints: /api/configuracion and /api/eventos
	req := httptest.NewRequest("GET", "/api/configuracion", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"tarifa":100`) {
		t.Fatalf("GET /api/configuracion falló (%d): %s", w.Code, w.Body.String())
	}

	req = httptest.NewRequest("GET", "/api/eventos", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("GET /api/eventos falló (%d)", w.Code)
	}
	var pubEvents []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &pubEvents); err != nil || len(pubEvents) != 4 {
		t.Fatalf("esperaba 4 eventos públicos, obtuve %d (%v)", len(pubEvents), err)
	}

	loginAs := func(user string) *http.Cookie {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"usuario": user, "contrasena": passwords[user]})
		r := httptest.NewRequest("POST", "/api/admin/login", bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		rw := httptest.NewRecorder()
		mux.ServeHTTP(rw, r)
		if rw.Code != 200 {
			t.Fatalf("login %s falló (%d): %s", user, rw.Code, rw.Body.String())
		}
		for _, c := range rw.Result().Cookies() {
			if c.Name == "lugano_session" {
				return c
			}
		}
		t.Fatalf("sin cookie de sesión para %s", user)
		return nil
	}

	doAuth := func(c *http.Cookie, method, path string, payload any) *httptest.ResponseRecorder {
		var body []byte
		if payload != nil {
			body, _ = json.Marshal(payload)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		if payload != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		r.AddCookie(c)
		rw := httptest.NewRecorder()
		mux.ServeHTTP(rw, r)
		return rw
	}

	// 2. Reception user permissions & reception operational flow
	recCookie := loginAs("recepcion")
	tomorrow := time.Now().In(zone).AddDate(0, 0, 1).Format("2006-01-02")

	// Reception cannot access settings, events admin, or manual payment without permission
	if rw := doAuth(recCookie, "GET", "/api/admin/configuracion", nil); rw.Code != 403 {
		t.Fatalf("recepción debía recibir 403 en configuración, recibió %d", rw.Code)
	}
	if rw := doAuth(recCookie, "GET", "/api/admin/eventos", nil); rw.Code != 403 {
		t.Fatalf("recepción debía recibir 403 en eventos admin, recibió %d", rw.Code)
	}

	// Reception creates a reservation via panel
	rwCreate := doAuth(recCookie, "POST", "/api/admin/reservaciones", map[string]any{
		"fecha":    tomorrow,
		"hora":     "19:00",
		"personas": 4,
		"nombre":   "Carlos Prueba",
		"telefono": "6181234567",
	})
	if rwCreate.Code != 201 {
		t.Fatalf("alta recepción falló (%d): %s", rwCreate.Code, rwCreate.Body.String())
	}
	var hold struct{ Folio string }
	_ = json.Unmarshal(rwCreate.Body.Bytes(), &hold)

	// Reception without manual payment permission gets 403 on manual payment
	if rw := doAuth(recCookie, "POST", "/api/admin/pagos/"+hold.Folio+"/manual", map[string]string{"metodo": "efectivo"}); rw.Code != 403 {
		t.Fatalf("recepción sin permiso debía recibir 403 en cobro manual, recibió %d", rw.Code)
	}

	// Owner logs in, pays manually, and reception marks arrival
	ownerCookie := loginAs("admin")
	if rw := doAuth(ownerCookie, "POST", "/api/admin/pagos/"+hold.Folio+"/manual", map[string]string{"metodo": "efectivo"}); rw.Code != 200 {
		t.Fatalf("cobro manual dueño falló (%d): %s", rw.Code, rw.Body.String())
	}

	// Reception agenda must NOT contain financial fields even after payment exists
	rwAgenda := doAuth(recCookie, "GET", "/api/admin/agenda", nil)
	if rwAgenda.Code != 200 {
		t.Fatalf("agenda recepción falló (%d)", rwAgenda.Code)
	}
	var agenda map[string]any
	_ = json.Unmarshal(rwAgenda.Body.Bytes(), &agenda)
	if cobros, _ := agenda["cobros"].([]any); len(cobros) != 0 {
		t.Fatalf("agenda de recepción incluyó cobros: %v", cobros)
	}
	reservas := agenda["reservas"].([]any)
	firstRes := reservas[0].(map[string]any)
	for _, k := range []string{"tarifa", "total", "pagos", "incidencia"} {
		if _, exists := firstRes[k]; exists {
			t.Fatalf("agenda de recepción incluyó campo financiero %q", k)
		}
	}

	// Reception marks arrival
	if rw := doAuth(recCookie, "POST", "/api/admin/reservaciones/"+hold.Folio+"/llegada", nil); rw.Code != 200 {
		t.Fatalf("llegada falló (%d): %s", rw.Code, rw.Body.String())
	}
}
