package payments

import (
	"context"
	"errors"
	"lugano/internal/platform/auth"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// DemoPayment confirma un apartado vigente como si el pago hubiera sido
// aprobado, sin pasar por Stripe. Sirve para probar el ticket y los avisos de
// WhatsApp de punta a punta. El dueño lo apaga en Configuración antes de
// cobrar en serio; el movimiento queda marcado con método "demo".
func (r Repo) DemoPayment(ctx context.Context, folio string) (string, error) {
	payID := "demo_" + uuid.NewString()
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		var enabled bool
		if err := tx.QueryRow(ctx, `SELECT demo_payments FROM service_config WHERE singleton`).Scan(&enabled); err != nil {
			return err
		}
		if !enabled {
			return ErrDemoOff
		}
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		var active bool
		var total int
		err := tx.QueryRow(ctx, `SELECT status='apartado' AND expires_at>clock_timestamp(), unit_price_mxn*cardinality(table_ids)
			FROM reservations WHERE folio=$1 FOR UPDATE`, folio).Scan(&active, &total)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknown
		}
		if err != nil {
			return err
		}
		if !active {
			return ErrClosed
		}
		if _, err := tx.Exec(ctx, `INSERT INTO payments(id,folio,status,amount,currency,approved_at,updated_at,incident,method,reference)
			VALUES($1,$2,'approved',$3,'MXN',now(),now(),'','demo','Pago de demostración')`, payID, folio, total); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reservations SET status='confirmada', confirmed_payment=$2 WHERE folio=$1`, folio, payID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO owner_alerts(folio) VALUES($1) ON CONFLICT DO NOTHING`, folio); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, "cliente", "pago_demo", folio, "")
	})
	return payID, err
}
