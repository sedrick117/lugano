package payments

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"lugano/internal/features/reservations"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPostgresLifecycle(t *testing.T) {
	url := os.Getenv("LUGANO_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requiere PostgreSQL local")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("URL inválida")
	}
	cfg.MaxConns = 1
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	// All writes including fixtures use session-local tables, which disappear when the pool closes.
	for _, file := range []string{"00001_reservations.sql", "00002_checkout.sql", "00004_reservation_occasion.sql", "00005_stripe.sql","00006_quotes.sql","00007_operations.sql","00008_settings_and_audit.sql","00009_whatsapp_notifications.sql","00010_demo_ticket_whatsapp.sql","00011_floor_layout.sql","00012_reservation_changes.sql"} {
		raw, err := os.ReadFile("../../platform/db/migrations/" + file)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.Split(string(raw), "-- +goose Down")[0]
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
	create := func() reservations.Hold {
		h, e := rr.Reserve(ctx, reservations.Input{Name: "Prueba", Phone: "+526181234567", Guests: 5}, start, 5)
		if e != nil {
			t.Fatal(e)
		}
		return h
	}
	h := create()
	called := 0
	pref := func(context.Context, Order) (Session, error) {
		called++
		return Session{ID: "cs_test_abc", URL: "https://checkout.stripe.com/c/pay/cs_test_abc"}, nil
	}
	for range 2 {
		if _, err = repo.Checkout(ctx, h.Folio, pref); err != nil {
			t.Fatal(err)
		}
	}
	if called != 1 {
		t.Fatal("duplicated preference")
	}
	now := time.Now().Truncate(time.Millisecond)
	p := Payment{ID: "cs_test_abc", Reference: h.Folio, Status: "approved", Currency: "MXN", Amount: "200.00", Approved: &now, Updated: now}
	for range 2 {
		if err = repo.Record(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	var state string
	check := func(folio, want string) {
		t.Helper()
		if err = pool.QueryRow(ctx, "SELECT status FROM reservations WHERE folio=$1", folio).Scan(&state); err != nil || state != want {
			t.Fatal(state, err)
		}
	}
	check(h.Folio, "confirmada")
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM owner_alerts").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if free, e := rr.Free(ctx, start); e != nil || free != 4 {
		t.Fatal(free, e)
	}
	rejected := create()
	p.ID = "cs_test_rejected"
	if _, err = pool.Exec(ctx, "UPDATE reservations SET stripe_session_id=$1 WHERE folio=$2", p.ID, rejected.Folio); err != nil {
		t.Fatal(err)
	}
	p.Reference = rejected.Folio
	p.Status = "rejected"
	p.Approved = nil
	if err = repo.Record(ctx, p); err != nil {
		t.Fatal(err)
	}
	check(rejected.Folio, "rechazada")
	replacement := create()
	p.Updated = p.Updated.Add(time.Second)
	p.Reference = rejected.Folio
	p.Status = "approved"
	p.Approved = &now
	if err = repo.Record(ctx, p); err != nil {
		t.Fatal(err)
	}
	check(rejected.Folio, "incidencia")
	check(replacement.Folio, "apartado")
	p.ID = "cs_test_replacement"
	if _, err = pool.Exec(ctx, "UPDATE reservations SET stripe_session_id=$1 WHERE folio=$2", p.ID, replacement.Folio); err != nil {
		t.Fatal(err)
	}
	p.Reference = replacement.Folio
	p.Amount = "1.00"
	if err = repo.Record(ctx, p); err != nil {
		t.Fatal(err)
	}
	check(replacement.Folio, "incidencia")
}
