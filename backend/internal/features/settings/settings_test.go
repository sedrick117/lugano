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

	tbl, err := AddTable(ctx, pool, owner, 7, "Terraza")
	if err != nil || tbl.Zona != "Terraza" {
		t.Fatal(tbl, err)
	}
	if _, err := UpdateTableZone(ctx, pool, owner, 7, "Ventanal"); err != nil {
		t.Fatal(err)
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
