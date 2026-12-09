package settings

import (
	"context"
	"errors"
	"lugano/internal/platform/auth"
	"os"
	"strings"
	"testing"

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
		"00003_admin_users.sql",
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

func TestSettingsTablesAndUsers(t *testing.T) {
	pool := openTestDB(t)
	ctx := context.Background()
	owner := auth.SessionUser{Usuario: "admin", Rol: "dueno"}

	cfg, err := UpdateConfig(ctx, pool, owner, ConfigInput{
		Tarifa:          150,
		VigenciaMinutos: 20,
		Horarios:        []string{"20:00", "14:00", "14:00"},
		Politica:        "Nueva política de prueba.",
		Direccion:       "Blvd. Guadiana 100",
		Telefonos:       "618 111 2233",
		Instagram:       "@lugano1994",
		WhatsAppPhone:   "+526181112233",
	})
	if err != nil || cfg.Tarifa != 150 || len(cfg.Horarios) != 2 || cfg.Horarios[0] != "14:00" {
		t.Fatalf("config inválida: %+v (%v)", cfg, err)
	}

	tbl, err := AddTable(ctx, pool, owner, Table{ID: 7, Zona: "Terraza"})
	if err != nil || tbl.Zona != "Terraza" || tbl.Sillas != 4 || tbl.Forma != "cuadrada" {
		t.Fatal(tbl, err)
	}
	x, y := int16(2), int16(1)
	if _, err := UpdateTable(ctx, pool, owner, Table{ID: 7, Zona: "Ventanal", Sillas: 6, Forma: "larga", X: &x, Y: &y}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateTable(ctx, pool, owner, Table{ID: 7, Zona: "Ventanal", Sillas: 20}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("20 sillas debe ser inválido: %v", err)
	}
	list, _ := ListTables(ctx, pool)
	if got := list[len(list)-1]; got.Sillas != 6 || got.Forma != "larga" || got.X == nil || *got.X != 2 {
		t.Fatalf("mesa editada: %+v", got)
	}
	if err := DeleteTable(ctx, pool, owner, 7); err != nil {
		t.Fatal(err)
	}

	created, err := CreateUser(ctx, pool, owner, UserCreateInput{
		Usuario:          "hostess1",
		Nombre:           "María",
		Rol:              "recepcion",
		PuedeCobroManual: false,
		Contrasena:       "LuganoPass2026",
	})
	if err != nil || created.PuedeCobroManual {
		t.Fatal(created, err)
	}
	updated, err := UpdateUser(ctx, pool, owner, created.ID, UserUpdateInput{
		Nombre:           "María G.",
		Rol:              "recepcion",
		PuedeCobroManual: true,
		Activo:           true,
	})
	if err != nil || !updated.PuedeCobroManual {
		t.Fatal(updated, err)
	}

	// Self-lockout guard
	ownerRec, err := CreateUser(ctx, pool, owner, UserCreateInput{
		Usuario:    "admin",
		Nombre:     "Administrador",
		Rol:        "dueno",
		Contrasena: "LuganoOwner2026",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateUser(ctx, pool, owner, ownerRec.ID, UserUpdateInput{
		Nombre: "Administrador",
		Rol:    "recepcion",
		Activo: true,
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict al auto-degradarse, obtuve %v", err)
	}
}
