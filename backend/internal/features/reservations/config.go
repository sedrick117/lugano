package reservations

import (
	"context"
	"github.com/jackc/pgx/v5"
	"time"
)

type Config struct {
	Unit, Minutes int
	Hours         []string
	Policy        string
}
type Querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func ReadConfig(ctx context.Context, q Querier) (Config, error) {
	var c Config
	err := q.QueryRow(ctx, "SELECT unit,minutes,hours,policy FROM service_config WHERE singleton").Scan(&c.Unit, &c.Minutes, &c.Hours, &c.Policy)
	return c, err
}
func (r Repository) Config(ctx context.Context) (Config, error) { return ReadConfig(ctx, r.Pool) }
func (s Service) config(ctx context.Context) (Config, error) {
	if reader, ok := s.Store.(interface {
		Config(context.Context) (Config, error)
	}); ok {
		return reader.Config(ctx)
	}
	return Config{Unit: UnitPrice, Minutes: 15, Hours: ServiceHours()}, nil
}
func ParseSlot(day, hour string) (time.Time, error) {
	z, _ := time.LoadLocation("America/Mexico_City")
	return time.ParseInLocation("2006-01-02 15:04", day+" "+hour, z)
}
