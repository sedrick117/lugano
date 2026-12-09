package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

type stubGateway struct {
	payment Payment
	session string
	lookups int
	expired []string
	refunds []string
}

func (g *stubGateway) CreateSession(context.Context, Order) (Session, error) {
	return Session{ID: "cs_test_123", URL: "https://checkout.stripe.com/c/pay/cs_test_123"}, nil
}
func (g *stubGateway) Lookup(context.Context, string) (Payment, error) {
	g.lookups++
	return g.payment, nil
}
func (g *stubGateway) SessionForIntent(context.Context, string) (string, error) {
	return g.session, nil
}
func (g *stubGateway) Expire(_ context.Context, id string) error {
	g.expired = append(g.expired, id)
	return nil
}
func (g *stubGateway) Refund(_ context.Context, id string) error {
	g.refunds = append(g.refunds, id)
	return nil
}

func signStripe(secret string, payload []byte) string {
	ts := fmt.Sprintf("%d", time.Now().Unix())
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "."))
	mac.Write(payload)
	return "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

func TestWebhookRejectionIdempotencyManualAndRefund(t *testing.T) {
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
		"00004_reservation_occasion.sql",
		"00005_stripe.sql",
		"00006_quotes.sql",
		"00007_operations.sql",
		"00008_settings_and_audit.sql",
		"00009_whatsapp_notifications.sql",
		"00010_demo_ticket_whatsapp.sql",
		"00011_floor_layout.sql",
		"00012_reservation_changes.sql",
	} {
		raw, err := os.ReadFile("../../platform/db/migrations/" + file)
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

	rr := reservations.Repository{Pool: pool}
	repo := Repo{Pool: pool}
	start := time.Now().Add(48 * time.Hour).Truncate(time.Second)

	h1, err := rr.Reserve(ctx, reservations.Input{Name: "Rechazo", Phone: "+526181111111", Guests: 4}, start, 4)
	if err != nil {
		t.Fatal(err)
	}
	gw := &stubGateway{session: "cs_test_fail1"}
	if _, err := repo.Checkout(ctx, h1.Folio, func(context.Context, Order) (Session, error) {
		return Session{ID: "cs_test_fail1", URL: "https://checkout.stripe.com/c/pay/cs_test_fail1"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	gw.payment = Payment{
		ID:        "cs_test_fail1",
		Reference: h1.Folio,
		Status:    "rejected",
		Currency:  "MXN",
		Amount:    json.Number("100.00"),
		Updated:   time.Now().UTC(),
	}

	svc := Service{Gateway: gw, Ledger: repo}
	mux := http.NewServeMux()
	secret := "whsec_test_secret"
	svc.Routes(mux, repo, secret)

	ev := []byte(`{"id":"evt_fail_1","type":"payment_intent.payment_failed","livemode":false,"data":{"object":{"id":"pi_123"}}}`)
	req := httptest.NewRequest("POST", "/api/pagos/webhook", bytes.NewReader(ev))
	req.Header.Set("Stripe-Signature", signStripe(secret, ev))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("webhook rechazo devolvió %d: %s", w.Code, w.Body.String())
	}
	if len(gw.expired) != 1 || gw.expired[0] != "cs_test_fail1" {
		t.Fatalf("esperaba expiración de sesión tras rechazo, obtuve %v", gw.expired)
	}
	free, err := rr.Free(ctx, start)
	if err != nil || free != 6 {
		t.Fatalf("esperaba 6 mesas libres tras rechazo, obtuve %d (%v)", free, err)
	}

	// Duplicate webhook event must not call Lookup again
	req2 := httptest.NewRequest("POST", "/api/pagos/webhook", bytes.NewReader(ev))
	req2.Header.Set("Stripe-Signature", signStripe(secret, ev))
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != 200 || gw.lookups != 1 {
		t.Fatalf("esperaba idempotencia de evento (code=%d lookups=%d)", w2.Code, gw.lookups)
	}

	// Manual payment + Refund
	h2, err := rr.Reserve(ctx, reservations.Input{Name: "Manual", Phone: "+526182222222", Guests: 4}, start, 4)
	if err != nil {
		t.Fatal(err)
	}
	owner := auth.SessionUser{Usuario: "admin", Rol: "dueno", PuedeCobroManual: true}
	payID, err := repo.ManualPayment(ctx, owner, h2.Folio, "efectivo", "caja-1")
	if err != nil {
		t.Fatal(err)
	}
	free, _ = rr.Free(ctx, start)
	if free != 5 {
		t.Fatalf("esperaba 5 mesas libres tras cobro manual, obtuve %d", free)
	}

	if err := repo.RefundPayment(ctx, owner, payID, gw.Refund); err != nil {
		t.Fatal(err)
	}
	free, _ = rr.Free(ctx, start)
	if free != 6 {
		t.Fatalf("esperaba 6 mesas libres tras reembolso, obtuve %d", free)
	}
}
