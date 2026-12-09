package reservations

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stub struct {
	n     int
	err   error
	calls int
}

func (f *stub) Free(context.Context, time.Time) (int, error) { return f.n, f.err }
func (f *stub) Reserve(_ context.Context, _ Input, _ time.Time, guests int) (Hold, error) {
	f.calls++
	n := countTables(guests)
	return Hold{Tables: n, Total: n * UnitPrice}, f.err
}
func (f *stub) Floor(context.Context, time.Time) ([]TableInfo, error) {
	out := []TableInfo{}
	for i := 1; i <= 6; i++ {
		out = append(out, TableInfo{ID: int16(i), Zona: "Salón", Free: i <= f.n})
	}
	return out, f.err
}

func TestFloorSuggestsTablesForGroup(t *testing.T) {
	s := service(&stub{n: 3})
	plan, err := s.Floor(context.Background(), "2026-12-08", "19:00", 7)
	if err != nil || plan.Needed != 2 || len(plan.Suggested) != 2 || plan.Zone != "Salón" {
		t.Fatal(plan, err)
	}
	if _, err := s.Floor(context.Background(), "2026-12-08", "10:00", 2); err != ErrInvalid {
		t.Fatal("hora fuera de servicio debe ser inválida", err)
	}
}

func service(f *stub) Service {
	return Service{Store: f, Zone: time.UTC, Now: func() time.Time { return time.Date(2026, 12, 8, 14, 0, 0, 0, time.UTC) }}
}
func TestAvailability(t *testing.T) {
	f := &stub{n: 2}
	s := service(f)
	ctx := context.Background()
	a, e := s.Availability(ctx, "2026-12-08", 5)
	if e != nil || len(a.Hours) != 4 || a.Hours[0] != "15:00" || a.Total != 200 {
		t.Fatal(a, e)
	}
	f.n = 1
	a, e = s.Availability(ctx, "2026-12-08", 5)
	if e != nil || len(a.Hours) != 0 {
		t.Fatal(a, e)
	}
	f.err = errors.New("db")
	_, e = s.Availability(ctx, "2026-12-08", 1)
	if e != f.err {
		t.Fatal(e)
	}
	_, e = s.Availability(ctx, "2026-12-07", 2)
	if e != ErrInvalid {
		t.Fatal(e)
	}
}
func TestCreate(t *testing.T) {
	f := &stub{}
	s := service(f)
	in := Input{Day: "2026-12-08", Hour: "15:00", Name: "Cliente", Phone: "6181234567", Guests: 5, Occasion: "cumpleanos", Notes: "Pastel"}
	h, e := s.Create(context.Background(), in)
	if e != nil || h.Tables != 2 || h.Total != 200 {
		t.Fatal(h, e)
	}
	f.err = ErrFull
	_, e = s.Create(context.Background(), in)
	if e != ErrFull {
		t.Fatal(e)
	}
	for _, bad := range []Input{
		{Day: in.Day, Hour: "13:00", Name: in.Name, Phone: in.Phone, Guests: 2},
		{Day: in.Day, Hour: "15:30", Name: in.Name, Phone: in.Phone, Guests: 2},
		{Day: in.Day, Hour: in.Hour, Name: " ", Phone: in.Phone, Guests: 2},
		{Day: in.Day, Hour: in.Hour, Name: in.Name, Phone: in.Phone, Guests: 13},
		{Day: in.Day, Hour: in.Hour, Name: in.Name, Phone: in.Phone, Guests: 2, Occasion: "otra", Notes: "   "},
	} {
		_, e = s.Create(context.Background(), bad)
		if e != ErrInvalid {
			t.Fatal(bad, e)
		}
	}
	if f.calls != 2 {
		t.Fatal(f.calls)
	}
}
