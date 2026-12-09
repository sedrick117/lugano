package reservations

import (
	"context"
	"errors"
	"slices"
	"time"
)

var ErrInvalid = errors.New("Revisa los datos de tu reservación.")
var ErrFull = errors.New("La disponibilidad cambió. Consulta los horarios nuevamente.")

type Hold struct {
	Folio   string    `json:"folio"`
	Starts  time.Time `json:"inicio"`
	Guests  int       `json:"personas"`
	Tables  int       `json:"mesas"`
	Total   int       `json:"total"`
	Expires time.Time `json:"vence"`
}
type Store interface {
	Free(context.Context, time.Time) (int, error)
	Reserve(context.Context, Input, time.Time, int) (Hold, error)
	Floor(context.Context, time.Time) ([]TableInfo, error)
}
type Service struct {
	Store Store
	Zone  *time.Location
	Now   func() time.Time
	// Notify despierta el envío de WhatsApp tras un alta cobrada o un cambio (opcional).
	Notify func()
}

func (s Service) wake() {
	if s.Notify != nil {
		s.Notify()
	}
}

const UnitPrice = 100

var hours = []string{"13:00", "15:00", "17:00", "19:00", "21:00"}

// ServiceHours devuelve los horarios de turno configurados para consulta del panel.
func ServiceHours() []string { return slices.Clone(hours) }

func countTables(guests int) int { return (guests + 3) / 4 }
func (s Service) validDay(day string, guests int) bool {
	now := s.Now().In(s.Zone)
	_, err := time.Parse("2006-01-02", day)
	return err == nil && guests >= 1 && guests <= 12 && day >= now.Format("2006-01-02") && day <= now.AddDate(0, 0, 90).Format("2006-01-02")
}
func (s Service) start(day, hour string) time.Time {
	t, _ := time.ParseInLocation("2006-01-02 15:04", day+" "+hour, s.Zone)
	return t
}
