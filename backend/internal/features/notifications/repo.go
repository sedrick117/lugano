package notifications

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo implementa Store sobre PostgreSQL.
type Repo struct {
	Pool *pgxpool.Pool
}

// ListPendingOwnerAlerts obtiene reservaciones confirmadas en owner_alerts sin aviso enviado aún.
func (r Repo) ListPendingOwnerAlerts(ctx context.Context, limit int) ([]ReservationContext, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT r.folio::text, r.starts_at, r.guest_name, COALESCE(r.phone, ''),
		       r.guests, r.table_ids, r.unit_price_mxn, COALESCE(r.occasion, ''),
		       COALESCE(sc.contact_address, 'Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque'),
		       COALESCE(sc.whatsapp_phone, '')
		FROM owner_alerts oa
		JOIN reservations r ON r.folio = oa.folio
		LEFT JOIN service_config sc ON sc.singleton = true
		WHERE r.status = 'confirmada'
		  AND NOT EXISTS (
			SELECT 1 FROM whatsapp_notifications wn
			WHERE wn.folio = oa.folio AND wn.kind = 'owner_alert'
		  )
		ORDER BY oa.created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReservationContexts(rows)
}

// ListPendingClientReminders obtiene reservaciones confirmadas dentro de la ventana de 2 horas antes sin recordatorio.
func (r Repo) ListPendingClientReminders(ctx context.Context, now time.Time, limit int) ([]ReservationContext, error) {
	windowEnd := now.Add(2 * time.Hour)
	rows, err := r.Pool.Query(ctx, `
		SELECT r.folio::text, r.starts_at, r.guest_name, COALESCE(r.phone, ''),
		       r.guests, r.table_ids, r.unit_price_mxn, COALESCE(r.occasion, ''),
		       COALESCE(sc.contact_address, 'Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque'),
		       COALESCE(sc.whatsapp_phone, '')
		FROM reservations r
		LEFT JOIN service_config sc ON sc.singleton = true
		WHERE r.status = 'confirmada'
		  AND r.arrived_at IS NULL
		  AND COALESCE(r.phone, '') <> ''
		  AND r.starts_at > $1
		  AND r.starts_at <= $2
		  AND NOT EXISTS (
			SELECT 1 FROM whatsapp_notifications wn
			WHERE wn.folio = r.folio AND wn.kind = 'client_reminder'
		  )
		ORDER BY r.starts_at ASC
		LIMIT $3
	`, now, windowEnd, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReservationContexts(rows)
}

func scanReservationContexts(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]ReservationContext, error) {
	var list []ReservationContext
	for rows.Next() {
		var item ReservationContext
		if err := rows.Scan(
			&item.Folio, &item.StartsAt, &item.GuestName, &item.GuestPhone,
			&item.Guests, &item.TableIDs, &item.UnitPriceMXN, &item.Occasion,
			&item.ContactAddress, &item.OwnerPhone,
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

// RecordResult registra el intento inicial de envío (sent o failed) de forma idempotente.
func (r Repo) RecordResult(ctx context.Context, folio, kind, recipient, body, status, externalID, errMsg string) error {
	var sentAt any
	if status == "sent" {
		now := time.Now()
		sentAt = now
	}
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO whatsapp_notifications (folio, kind, recipient, message_body, status, external_id, error_message, attempts, sent_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8)
		ON CONFLICT (folio, kind) DO NOTHING
	`, folio, kind, recipient, body, status, externalID, errMsg, sentAt)
	return err
}

// ListRecent devuelve las últimas notificaciones registradas para el panel administrativo.
func (r Repo) ListRecent(ctx context.Context, limit int) ([]NotificationRecord, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, folio::text, kind, recipient, message_body, status, external_id, error_message, attempts, sent_at, created_at
		FROM whatsapp_notifications
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []NotificationRecord
	for rows.Next() {
		var rec NotificationRecord
		if err := rows.Scan(
			&rec.ID, &rec.Folio, &rec.Kind, &rec.Recipient, &rec.MessageBody,
			&rec.Status, &rec.ExternalID, &rec.ErrorMessage, &rec.Attempts, &rec.SentAt, &rec.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, rec)
	}
	return list, rows.Err()
}

// GetByID obtiene una notificación por ID para reintento manual.
func (r Repo) GetByID(ctx context.Context, id int64) (NotificationRecord, error) {
	var rec NotificationRecord
	err := r.Pool.QueryRow(ctx, `
		SELECT id, folio::text, kind, recipient, message_body, status, external_id, error_message, attempts, sent_at, created_at
		FROM whatsapp_notifications
		WHERE id = $1
	`, id).Scan(
		&rec.ID, &rec.Folio, &rec.Kind, &rec.Recipient, &rec.MessageBody,
		&rec.Status, &rec.ExternalID, &rec.ErrorMessage, &rec.Attempts, &rec.SentAt, &rec.CreatedAt,
	)
	return rec, err
}

// UpdateRetryResult actualiza el resultado tras un reintento manual.
func (r Repo) UpdateRetryResult(ctx context.Context, id int64, status, externalID, errMsg string) error {
	var sentAt any
	if status == "sent" {
		now := time.Now()
		sentAt = now
	}
	_, err := r.Pool.Exec(ctx, `
		UPDATE whatsapp_notifications
		SET status = $2,
		    external_id = CASE WHEN $3 <> '' THEN $3 ELSE external_id END,
		    error_message = $4,
		    attempts = attempts + 1,
		    sent_at = COALESCE($5, sent_at),
		    updated_at = now()
		WHERE id = $1
	`, id, status, externalID, errMsg, sentAt)
	return err
}
