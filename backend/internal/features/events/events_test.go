package events

import (
	"context"
	"errors"
	"lugano/internal/features/reservations"
	"lugano/internal/platform/auth"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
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
	t.Cleanup(pool.Close)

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
	return pool
}

func TestEventsAndBlocks(t *testing.T) {
	pool := openTestDB(t)
	ctx := context.Background()
	zone, _ := time.LoadLocation("America/Mexico_City")
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, zone)
	owner := auth.SessionUser{Usuario: "admin", Rol: "dueno"}

	initial, err := ListPublished(ctx, pool)
	if err != nil || len(initial) != 4 {
		t.Fatalf("esperaba 4 eventos iniciales publicados, obtuve %d (%v)", len(initial), err)
	}

	ev, err := CreateEvent(ctx, pool, owner, EventInput{
		EventContent: EventContent{
			IsoDate:     "2027-02-14",
			Title:       "Cena de San Valentín",
			Description: "Menú especial de temporada",
			Zone:        "Salón nogal",
		},
		Published: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := ListPublished(ctx, pool)
	if len(pub) != 4 {
		t.Fatalf("evento no publicado no debe aparecer en /api/eventos (len=%d)", len(pub))
	}
	if err := SetPublished(ctx, pool, owner, ev.ID, true); err != nil {
		t.Fatal(err)
	}
	pub, _ = ListPublished(ctx, pool)
	if len(pub) != 5 {
		t.Fatalf("esperaba 5 eventos publicados, obtuve %d", len(pub))
	}

	// Block tables 1 and 2 at 2026-12-10 19:00
	block, err := CreateBlock(ctx, pool, zone, func() time.Time { return now }, owner, BlockInput{
		Title:  "Cena privada directiva",
		Day:    "2026-12-10",
		Hour:   "19:00",
		Tables: []int16{1, 2},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Free tables must now be 4 instead of 6
	slot, _ := time.ParseInLocation("2006-01-02 15:04", "2026-12-10 19:00", zone)
	free, err := reservations.Repository{Pool: pool}.Free(ctx, slot)
	if err != nil || free != 4 {
		t.Fatalf("esperaba 4 mesas libres tras bloqueo, obtuve %d (%v)", free, err)
	}

	// Overlapping block must fail with ErrConflict
	_, err = CreateBlock(ctx, pool, zone, func() time.Time { return now }, owner, BlockInput{
		Title:  "Otro bloqueo",
		Day:    "2026-12-10",
		Hour:   "19:00",
		Tables: []int16{2, 3},
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict, obtuve %v", err)
	}

	if err := DeleteBlock(ctx, pool, owner, block.ID); err != nil {
		t.Fatal(err)
	}
	free, _ = reservations.Repository{Pool: pool}.Free(ctx, slot)
	if free != 6 {
		t.Fatalf("esperaba 6 mesas libres al eliminar bloqueo, obtuve %d", free)
	}
}
