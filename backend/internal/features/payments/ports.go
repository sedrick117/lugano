package payments

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var ErrClosed = errors.New("El apartado ya no está disponible para pago.")
var ErrSetup = errors.New("Stripe de prueba está pendiente de configuración.")
var ErrUnknown = errors.New("No encontramos el apartado.")
var ErrConflict = errors.New("No hay mesas disponibles para confirmar este cobro manual.")
var ErrInvalid = errors.New("Revisa los datos del movimiento.")
var ErrDemoOff = errors.New("El pago de demostración está desactivado.")

type Session struct{ ID, URL string }
type Order struct {
	Folio        string
	Unit, Tables int
	Expires      time.Time
}
type Payment struct {
	ID        string      `json:"id"`
	Reference string      `json:"external_reference"`
	Status    string      `json:"status"`
	Currency  string      `json:"currency_id"`
	Amount    json.Number `json:"transaction_amount"`
	Live      bool        `json:"live_mode"`
	Approved  *time.Time  `json:"date_approved"`
	Updated   time.Time   `json:"date_last_updated"`
}
type Gateway interface {
	CreateSession(context.Context, Order) (Session, error)
	Lookup(context.Context, string) (Payment, error)
}
type Ledger interface {
	Checkout(context.Context, string, func(context.Context, Order) (Session, error)) (string, error)
	Record(context.Context, Payment) error
}
type Service struct {
	Gateway Gateway
	Ledger  Ledger
	// Notify despierta al envío de WhatsApp en cuanto una reserva se confirma.
	Notify func()
}

func (s Service) Start(ctx context.Context, folio string) (string, error) {
	if s.Gateway == nil {
		return "", ErrSetup
	}
	return s.Ledger.Checkout(ctx, folio, s.Gateway.CreateSession)
}
func (s Service) Sync(ctx context.Context, id, reference string) error {
	if s.Gateway == nil {
		return ErrSetup
	}
	p, err := s.Gateway.Lookup(ctx, id)
	if err != nil {
		return err
	}
	if p.Live || p.ID == "" || p.ID != id || p.Reference == "" || p.Updated.IsZero() || p.Amount.String() == "" || (reference != "" && reference != p.Reference) {
		return ErrUnknown
	}
	if err := s.Ledger.Record(ctx, p); err != nil {
		return err
	}
	if p.Status == "rejected" {
		if closer, ok := s.Gateway.(interface{ Expire(context.Context, string) error }); ok {
			_ = closer.Expire(ctx, id)
		}
	}
	return nil
}
