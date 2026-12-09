package payments

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"lugano/internal/features/reservations"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDemoPaymentConfirmsOnceAndCanBeDisabled(t *testing.T) {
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
	for _, file := range []string{"00001_reservations.sql", "00002_checkout.sql", "00004_reservation_occasion.sql", "00005_stripe.sql",
		"00006_quotes.sql", "00007_operations.sql", "00008_settings_and_audit.sql", "00009_whatsapp_notifications.sql", "00010_demo_ticket_whatsapp.sql", "00011_floor_layout.sql","00012_reservation_changes.sql"} {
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

	h, err := reservations.Repository{Pool: pool}.Reserve(ctx, reservations.Input{Name: "Demo", Phone: "+526181111111", Guests: 2}, time.Now().Add(48*time.Hour), 2)
	if err != nil {
		t.Fatal(err)
	}
	repo := Repo{Pool: pool}
	if _, err := repo.DemoPayment(ctx, h.Folio); err != nil {
		t.Fatal(err)
	}
	var status string
	var alerts int
	_ = pool.QueryRow(ctx, `SELECT status, (SELECT count(*) FROM owner_alerts WHERE folio=$1) FROM reservations WHERE folio=$1`, h.Folio).Scan(&status, &alerts)
	if status != "confirmada" || alerts != 1 {
		t.Fatalf("esperaba confirmada con un aviso en cola, obtuve %s / %d", status, alerts)
	}
	if _, err := repo.DemoPayment(ctx, h.Folio); !errors.Is(err, ErrClosed) {
		t.Fatalf("un segundo pago demo debe rechazarse: %v", err)
	}

	h2, _ := reservations.Repository{Pool: pool}.Reserve(ctx, reservations.Input{Name: "Demo 2", Phone: "+526181111112", Guests: 2}, time.Now().Add(48*time.Hour), 2)
	_, _ = pool.Exec(ctx, `UPDATE service_config SET demo_payments=false`)
	if _, err := repo.DemoPayment(ctx, h2.Folio); !errors.Is(err, ErrDemoOff) {
		t.Fatalf("con la demo apagada debe responder ErrDemoOff: %v", err)
	}
}
