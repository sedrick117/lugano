package payments

import (
	"context"
	"errors"
	"fmt"
	"lugano/internal/platform/auth"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct{ Pool *pgxpool.Pool }

func (r Repo) Checkout(ctx context.Context, folio string, create func(context.Context, Order) (Session, error)) (string, error) {
	var checkout, sessionID string
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		var o Order
		var active bool
		err := tx.QueryRow(ctx, `SELECT folio::text,unit_price_mxn,cardinality(table_ids),expires_at,status='apartado' AND expires_at>clock_timestamp(),coalesce(checkout_url,''),coalesce(stripe_session_id,'') FROM reservations WHERE folio=$1 FOR UPDATE`, folio).Scan(&o.Folio, &o.Unit, &o.Tables, &o.Expires, &active, &checkout, &sessionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknown
		}
		if err != nil {
			return err
		}
		if !active {
			return ErrClosed
		}
		if sessionID != "" {
			return nil
		}
		session, err := create(ctx, o)
		if err != nil {
			return err
		}
		checkout = session.URL
		_, err = tx.Exec(ctx, "UPDATE reservations SET checkout_url=$2,stripe_session_id=$3 WHERE folio=$1", folio, checkout, session.ID)
		return err
	})
	return checkout, err
}

func (r Repo) Record(ctx context.Context, p Payment) error {
	return pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		var state, winner string
		var matches, available bool
		err := tx.QueryRow(ctx, `SELECT status,coalesce(confirmed_payment,''),unit_price_mxn*cardinality(table_ids)=$2::numeric,
 starts_at>clock_timestamp() AND NOT EXISTS(SELECT 1 FROM reservations b WHERE b.folio<>a.folio AND b.starts_at=a.starts_at AND b.table_ids && a.table_ids AND (b.status='confirmada' OR (b.status='apartado' AND b.expires_at>clock_timestamp())))
 AND NOT EXISTS(SELECT 1 FROM table_blocks bl WHERE bl.starts_at=a.starts_at AND bl.table_ids && a.table_ids)
 FROM reservations a WHERE folio=$1 AND stripe_session_id=$3 FOR UPDATE`, p.Reference, p.Amount.String(), p.ID).Scan(&state, &winner, &matches, &available)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknown
		}
		if err != nil {
			return err
		}
		id := p.ID
		issue := ""
		next := state
		switch p.Status {
		case "approved":
			switch {
			case state == "cancelada":
				issue = "Cobro de reservación cancelada"
			case !matches || p.Currency != "MXN" || p.Approved == nil:
				issue = "Revisar importe, moneda o fecha de cobro"
			case winner != "" && winner != id:
				issue = "Segundo cobro para el mismo folio"
			case winner == id:
				next = "confirmada"
			case !available:
				issue = "Cobro tardío sin mesas disponibles"
			default:
				next = "confirmada"
				winner = id
			}
		case "expired":
			if state == "apartado" {
				next = "vencido"
			}
		case "rejected", "cancelled":
			if state == "apartado" {
				next = "rechazada"
			}
		case "refunded", "charged_back":
			if winner == id {
				issue = "Pago devuelto o contracargo"
				winner = ""
				next = "incidencia"
			}
		}
		if issue != "" && winner == "" && state != "cancelada" {
			next = "incidencia"
		}
		tag, err := tx.Exec(ctx, `INSERT INTO payments(id,folio,status,amount,currency,approved_at,updated_at,incident) VALUES($1,$2,$3,$4::numeric,$5,$6,$7,$8)
 ON CONFLICT(id) DO UPDATE SET status=excluded.status,amount=excluded.amount,currency=excluded.currency,approved_at=excluded.approved_at,updated_at=excluded.updated_at,incident=excluded.incident WHERE payments.folio=excluded.folio AND payments.updated_at<excluded.updated_at`, id, p.Reference, p.Status, p.Amount.String(), p.Currency, p.Approved, p.Updated, issue)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE reservations SET status=$2,confirmed_payment=nullif($3,'') WHERE folio=$1`, p.Reference, next, winner); err != nil {
			return err
		}
		if next == "confirmada" && state != "confirmada" {
			_, err = tx.Exec(ctx, "INSERT INTO owner_alerts(folio) VALUES($1) ON CONFLICT DO NOTHING", p.Reference)
		}
		return err
	})
}

func (r Repo) HasProcessedEvent(ctx context.Context, eventID string) (bool, error) {
	if eventID == "" {
		return false, nil
	}
	var exists bool
	err := r.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM stripe_events WHERE id=$1)`, eventID).Scan(&exists)
	return exists, err
}

func (r Repo) MarkProcessedEvent(ctx context.Context, eventID, eventType string) error {
	if eventID == "" {
		return nil
	}
	_, err := r.Pool.Exec(ctx, `INSERT INTO stripe_events(id,event_type) VALUES($1,$2) ON CONFLICT DO NOTHING`, eventID, eventType)
	return err
}

func (r Repo) ManualPayment(ctx context.Context, actor auth.SessionUser, folio, method, reference string) (string, error) {
	method = strings.ToLower(strings.TrimSpace(method))
	if method == "" {
		method = "efectivo"
	}
	reference = strings.TrimSpace(reference)
	if !slices.Contains([]string{"efectivo", "terminal", "transferencia"}, method) || utf8.RuneCountInString(reference) > 80 {
		return "", ErrInvalid
	}
	payID := "manual_" + uuid.NewString()
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		var state string
		var total int
		var available bool
		err := tx.QueryRow(ctx, `SELECT status, unit_price_mxn*cardinality(table_ids),
			starts_at>clock_timestamp() AND NOT EXISTS(SELECT 1 FROM reservations b WHERE b.folio<>a.folio AND b.starts_at=a.starts_at AND b.table_ids && a.table_ids AND (b.status='confirmada' OR (b.status='apartado' AND b.expires_at>clock_timestamp())))
			AND NOT EXISTS(SELECT 1 FROM table_blocks bl WHERE bl.starts_at=a.starts_at AND bl.table_ids && a.table_ids)
			FROM reservations a WHERE folio=$1 FOR UPDATE`, folio).Scan(&state, &total, &available)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknown
		}
		if err != nil {
			return err
		}
		if state != "apartado" && state != "vencido" && state != "rechazada" {
			return ErrClosed
		}
		if !available {
			return ErrConflict
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO payments(id,folio,status,amount,currency,approved_at,updated_at,incident,method,reference)
			 VALUES($1,$2,'approved',$3,'MXN',now(),now(),'',$4,$5)`,
			payID, folio, total, method, reference,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reservations SET status='confirmada', confirmed_payment=$2 WHERE folio=$1`, folio, payID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO owner_alerts(folio) VALUES($1) ON CONFLICT DO NOTHING`, folio); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "cobro_manual", folio, fmt.Sprintf("%s %d MXN", method, total))
	})
	return payID, err
}

func (r Repo) RefundPayment(ctx context.Context, actor auth.SessionUser, paymentID string, gatewayRefund func(context.Context, string) error) error {
	return pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		var folio, status string
		err := tx.QueryRow(ctx, `SELECT folio::text, status FROM payments WHERE id=$1 FOR UPDATE`, paymentID).Scan(&folio, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknown
		}
		if err != nil {
			return err
		}
		if status != "approved" {
			return ErrClosed
		}
		if strings.HasPrefix(paymentID, "cs_test_") {
			if gatewayRefund == nil {
				return ErrSetup
			}
			if err := gatewayRefund(ctx, paymentID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE payments SET status='refunded', updated_at=now(), incident='' WHERE id=$1`, paymentID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reservations SET status='cancelada', confirmed_payment=NULL WHERE folio=$1 AND (confirmed_payment=$2 OR status='confirmada')`, folio, paymentID); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "reembolso", folio, paymentID)
	})
}
