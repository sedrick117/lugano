package reservations

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"lugano/internal/platform/auth"
)

// Un ticket confirmado entra una sola vez; el segundo escaneo responde "usado".
func TestTicketSingleUseAndOwnerDelete(t *testing.T) {
	pool := openTestDB(t)
	ctx := context.Background()
	zone, _ := time.LoadLocation("America/Mexico_City")
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, zone)
	svc := Service{Store: Repository{Pool: pool}, Zone: zone, Now: func() time.Time { return now }}
	rec := auth.SessionUser{Usuario: "recepcion", Rol: "recepcion"}
	owner := auth.SessionUser{Usuario: "admin", Rol: "dueno", PuedeCobroManual: true}

	h, err := svc.AdminCreate(ctx, pool, owner, AdminInput{
		Input:       Input{Day: "2026-12-09", Hour: "19:00", Name: "Marta", Phone: "6181112233", Guests: 3},
		CobroManual: true, Metodo: "efectivo",
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.CheckIn(ctx, pool, rec, "https://lugano.test/ticket/"+h.Folio, false)
	if err != nil || res.Result != CheckinOK || res.By != "recepcion" {
		t.Fatalf("primer escaneo: %+v %v", res, err)
	}
	res, err = svc.CheckIn(ctx, pool, rec, h.Folio, false)
	if err != nil || res.Result != CheckinUsed || res.Arrived == nil {
		t.Fatalf("segundo escaneo debe quedar inutilizable: %+v %v", res, err)
	}
	if res, _ := svc.CheckIn(ctx, pool, rec, strings.ToUpper(h.Folio[:8]), false); res.Result != CheckinUsed {
		t.Fatalf("el folio corto debe reconocerse: %+v", res)
	}
	if res, _ := svc.CheckIn(ctx, pool, rec, "no-es-un-folio", false); res.Result != CheckinUnknown {
		t.Fatalf("código basura: %+v", res)
	}

	// Mañana: ticket de otro día pide confirmación.
	h2, err := svc.AdminCreate(ctx, pool, owner, AdminInput{
		Input:       Input{Day: "2026-12-10", Hour: "19:00", Name: "Iván", Phone: "6181112244", Guests: 2},
		CobroManual: true, Metodo: "efectivo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res, _ := svc.CheckIn(ctx, pool, rec, h2.Folio, false); res.Result != CheckinOtherDay {
		t.Fatalf("esperaba otro_dia: %+v", res)
	}

	// Edición dentro de las mismas mesas sí; cambiar a 9 personas (3 mesas) no.
	if err := svc.Edit(ctx, pool, rec, h2.Folio, EditInput{Name: "Iván R.", Phone: "6181112244", Guests: 4}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Edit(ctx, pool, rec, h2.Folio, EditInput{Name: "Iván", Phone: "6181112244", Guests: 9}); !errors.Is(err, ErrTablesChange) {
		t.Fatalf("esperaba ErrTablesChange, obtuve %v", err)
	}

	if err := svc.Delete(ctx, pool, rec, h2.Folio); !errors.Is(err, ErrForbidden) {
		t.Fatalf("recepción no puede eliminar: %v", err)
	}
	if err := svc.Delete(ctx, pool, owner, h2.Folio); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM reservations WHERE folio=$1`, h2.Folio).Scan(&n)
	if n != 0 {
		t.Fatal("la reservación debía borrarse")
	}
}
