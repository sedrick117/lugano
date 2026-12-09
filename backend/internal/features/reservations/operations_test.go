package reservations

import (
	"context"
	"errors"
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

func TestReceptionOperations(t *testing.T) {
	pool := openTestDB(t)
	ctx := context.Background()
	zone, _ := time.LoadLocation("America/Mexico_City")
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, zone)
	svc := Service{Store: Repository{Pool: pool}, Zone: zone, Now: func() time.Time { return now }}

	recUser := auth.SessionUser{Usuario: "recepcion", Rol: "recepcion", PuedeCobroManual: false}
	ownerUser := auth.SessionUser{Usuario: "admin", Rol: "dueno", PuedeCobroManual: true}

	day := "2026-12-09"
	// Reception without permission cannot do manual payment
	_, err := svc.AdminCreate(ctx, pool, recUser, AdminInput{
		Input:       Input{Day: day, Hour: "19:00", Name: "Luis", Phone: "6181234567", Guests: 2},
		CobroManual: true,
	})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("esperaba ErrForbidden, obtuve %v", err)
	}

	// Reception can create an apartado
	h1, err := svc.AdminCreate(ctx, pool, recUser, AdminInput{
		Input: Input{Day: day, Hour: "19:00", Name: "Luis", Phone: "6181234567", Guests: 2},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Cannot mark arrival on apartado
	if err := svc.MarkArrival(ctx, pool, recUser, h1.Folio); !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict al registrar llegada en apartado, obtuve %v", err)
	}

	// Owner creates confirmed reservation with manual payment on table 2
	h2, err := svc.AdminCreate(ctx, pool, ownerUser, AdminInput{
		Input:       Input{Day: day, Hour: "19:00", Name: "Sofía", Phone: "6187654321", Guests: 4},
		Tables:      []int16{2},
		CobroManual: true,
		Metodo:      "efectivo",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Mark arrival succeeds on confirmed reservation
	if err := svc.MarkArrival(ctx, pool, recUser, h2.Folio); err != nil {
		t.Fatal(err)
	}

	// Change table of h1 to occupied table 2 must fail with ErrFull
	if err := svc.ChangeTables(ctx, pool, recUser, h1.Folio, []int16{2}, true); !errors.Is(err, ErrFull) {
		t.Fatalf("esperaba ErrFull, obtuve %v", err)
	}
	// Change table of h1 to free table 4 must succeed
	if err := svc.ChangeTables(ctx, pool, recUser, h1.Folio, []int16{4}, true); err != nil {
		t.Fatal(err)
	}

	// Un apartado sin pagar no genera aviso de cambio: aún no tiene ticket.
	var changes int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM reservation_changes WHERE folio=$1`, h1.Folio).Scan(&changes); err != nil || changes != 0 {
		t.Fatalf("un apartado no debe avisar cambios: %d (%v)", changes, err)
	}
	// Una reserva confirmada sí: se guarda lo anterior y si se avisa al cliente.
	h3, err := svc.AdminCreate(ctx, pool, ownerUser, AdminInput{
		Input:       Input{Day: day, Hour: "15:00", Name: "Lucía", Phone: "6181234567", Guests: 2},
		Tables:      []int16{5},
		CobroManual: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Reschedule(ctx, pool, recUser, h3.Folio, day, "13:00", []int16{6}, false); err != nil {
		t.Fatal(err)
	}
	var prevStart time.Time
	var prevTables []int16
	var notify bool
	if err := pool.QueryRow(ctx, `SELECT prev_starts_at, prev_table_ids, notify_client FROM reservation_changes WHERE folio=$1`, h3.Folio).
		Scan(&prevStart, &prevTables, &notify); err != nil {
		t.Fatal(err)
	}
	if prevStart.In(zone).Format("15:04") != "15:00" || len(prevTables) != 1 || prevTables[0] != 5 || notify {
		t.Fatalf("cambio mal registrado: %v %v %v", prevStart, prevTables, notify)
	}

	// Fill all 6 tables at 21:00 and verify reschedule fails without releasing h1's old slot
	for _, g := range []int{12, 12} {
		if _, err := svc.AdminCreate(ctx, pool, ownerUser, AdminInput{
			Input:       Input{Day: day, Hour: "21:00", Name: "Grupo", Phone: "6180000001", Guests: g},
			CobroManual: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Reschedule(ctx, pool, recUser, h1.Folio, day, "21:00", nil, true); !errors.Is(err, ErrFull) {
		t.Fatalf("esperaba ErrFull al reprogramar a turno lleno, obtuve %v", err)
	}
	// Verify h1 still holds 19:00
	var status string
	var starts time.Time
	if err := pool.QueryRow(ctx, `SELECT status, starts_at FROM reservations WHERE folio=$1`, h1.Folio).Scan(&status, &starts); err != nil {
		t.Fatal(err)
	}
	if status != "apartado" || starts.In(zone).Format("15:04") != "19:00" {
		t.Fatalf("h1 cambió indebidamente: %s %v", status, starts)
	}

	// Reschedule h1 to 17:00 succeeds
	if err := svc.Reschedule(ctx, pool, recUser, h1.Folio, day, "17:00", nil, true); err != nil {
		t.Fatal(err)
	}

	// Cancel h1 frees table at 17:00
	if err := svc.Cancel(ctx, pool, recUser, h1.Folio, nil); err != nil {
		t.Fatal(err)
	}
	free17, err := Repository{Pool: pool}.Free(ctx, svc.start(day, "17:00"))
	if err != nil || free17 != 6 {
		t.Fatalf("esperaba 6 mesas libres tras cancelar, obtuve %d (%v)", free17, err)
	}
}
