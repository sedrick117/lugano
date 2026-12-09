package reports

import (
	"context"
	"encoding/json"
	"errors"
	"lugano/internal/platform/auth"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type stub struct{ err error }

func (s stub) Dashboard(context.Context) (json.RawMessage, error) {
	return json.RawMessage(`{"reservas":[]}`), s.err
}
func TestDashboard(t *testing.T) {
	for _, c := range []struct {
		err  error
		code int
	}{{nil, 200}, {errors.New("offline"), 503}} {
		w := httptest.NewRecorder()
		Dashboard(stub{c.err})(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != c.code {
			t.Fatal(w.Code)
		}
	}
}

func TestDashboardRoleFiltering(t *testing.T) {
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

	folio := "11111111-1111-1111-1111-111111111111"
	start := time.Now().Add(24 * time.Hour)
	if _, err := pool.Exec(ctx,
		`INSERT INTO reservations(folio,starts_at,guest_name,guests,table_ids,unit_price_mxn,expires_at,status)
		 VALUES($1,$2,'Ana',2,ARRAY[1]::smallint[],100,$2,'confirmada')`, folio, start); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO payments(id,folio,status,amount,currency,approved_at,updated_at,incident)
		 VALUES('cs_test_1',$1,'approved',100,'MXN',now(),now(),'Prueba')`, folio); err != nil {
		t.Fatal(err)
	}

	repo := Repo{Pool: pool}

	recRaw, err := repo.Dashboard(auth.WithUser(ctx, auth.SessionUser{Usuario: "recepcion", Rol: "recepcion"}))
	if err != nil {
		t.Fatal(err)
	}
	var recPayload struct {
		Reservas []map[string]any `json:"reservas"`
		Cobros   []map[string]any `json:"cobros"`
	}
	if err := json.Unmarshal(recRaw, &recPayload); err != nil {
		t.Fatal(err)
	}
	if len(recPayload.Cobros) != 0 {
		t.Fatalf("recepción no debe recibir cobros, recibió %d", len(recPayload.Cobros))
	}
	for _, field := range []string{"tarifa", "total", "pagos", "incidencia"} {
		if _, ok := recPayload.Reservas[0][field]; ok {
			t.Fatalf("recepción no debe recibir el campo %q", field)
		}
	}

	ownRaw, err := repo.Dashboard(auth.WithUser(ctx, auth.SessionUser{Usuario: "admin", Rol: "dueno"}))
	if err != nil {
		t.Fatal(err)
	}
	var ownPayload struct {
		Reservas []map[string]any `json:"reservas"`
		Cobros   []map[string]any `json:"cobros"`
	}
	if err := json.Unmarshal(ownRaw, &ownPayload); err != nil {
		t.Fatal(err)
	}
	if len(ownPayload.Cobros) == 0 {
		t.Fatal("dueño debe recibir cobros")
	}
	for _, field := range []string{"tarifa", "total", "pagos", "incidencia"} {
		if _, ok := ownPayload.Reservas[0][field]; !ok {
			t.Fatalf("dueño debe recibir el campo %q", field)
		}
	}
}
