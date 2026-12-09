package notifications

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"lugano/internal/platform/auth"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo implementa Store y SettingsStore sobre PostgreSQL.
type Repo struct {
	Pool *pgxpool.Pool
}

const contextColumns = `
	SELECT r.folio::text, r.starts_at, r.guest_name, COALESCE(r.phone, ''),
	       r.guests, r.table_ids,
	       COALESCE((SELECT string_agg(DISTINCT t.zone, ' · ') FROM dining_tables t WHERE t.id = ANY(r.table_ids)), ''),
	       r.unit_price_mxn, COALESCE(r.occasion, ''), COALESCE(r.notes, ''),
	       COALESCE(sc.contact_address, ''), COALESCE(sc.contact_phones, ''),
	       COALESCE((SELECT p.method FROM payments p WHERE p.id = r.confirmed_payment), '')`

// ListPendingConfirmations devuelve reservas confirmadas cuyo aviso aún no se procesa.
func (r Repo) ListPendingConfirmations(ctx context.Context, limit int) ([]ReservationContext, error) {
	rows, err := r.Pool.Query(ctx, contextColumns+`
		FROM owner_alerts oa
		JOIN reservations r ON r.folio = oa.folio
		LEFT JOIN service_config sc ON sc.singleton
		WHERE r.status = 'confirmada' AND oa.processed_at IS NULL
		ORDER BY oa.created_at
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return scanContexts(rows)
}

func (r Repo) MarkConfirmationProcessed(ctx context.Context, folio string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE owner_alerts SET processed_at = now() WHERE folio = $1`, folio)
	return err
}

// ListPendingClientReminders obtiene reservas confirmadas que empiezan en las próximas 2 horas.
func (r Repo) ListPendingClientReminders(ctx context.Context, now time.Time, limit int) ([]ReservationContext, error) {
	rows, err := r.Pool.Query(ctx, contextColumns+`
		FROM reservations r
		LEFT JOIN service_config sc ON sc.singleton
		WHERE r.status = 'confirmada'
		  AND r.arrived_at IS NULL
		  AND COALESCE(r.phone, '') <> ''
		  AND r.starts_at > $1 AND r.starts_at <= $2
		  -- Un recordatorio enviado para un horario anterior no cuenta si la reserva se reprogramó.
		  AND NOT EXISTS (SELECT 1 FROM whatsapp_notifications wn WHERE wn.folio = r.folio AND wn.kind = 'client_reminder'
		                  AND wn.created_at >= r.starts_at - interval '2 hours 5 minutes')
		  -- Si la confirmación salió dentro de las 2 horas previas, ya hace las veces de recordatorio.
		  AND NOT EXISTS (SELECT 1 FROM whatsapp_notifications wn WHERE wn.folio = r.folio AND wn.kind = 'client_confirmation'
		                  AND wn.status = 'sent' AND wn.created_at > r.starts_at - interval '2 hours')
		ORDER BY r.starts_at
		LIMIT $3`, now, now.Add(2*time.Hour), limit)
	if err != nil {
		return nil, err
	}
	return scanContexts(rows)
}

// ListUnpaidHolds: apartados que no se pagaron en los primeros minutos y aún
// tienen tiempo antes de vencer. Se avisa una sola vez por folio.
func (r Repo) ListUnpaidHolds(ctx context.Context, now time.Time, limit int) ([]ReservationContext, error) {
	rows, err := r.Pool.Query(ctx, contextColumns+`, r.expires_at
		FROM reservations r
		LEFT JOIN service_config sc ON sc.singleton
		WHERE r.status = 'apartado'
		  AND COALESCE(r.phone, '') <> ''
		  AND r.expires_at > $1::timestamptz + interval '2 minutes'
		  AND r.expires_at <= $1::timestamptz + make_interval(mins => GREATEST(COALESCE(sc.minutes, 15) - 3, 1))
		  AND NOT EXISTS (SELECT 1 FROM whatsapp_notifications wn WHERE wn.folio = r.folio AND wn.kind = 'client_pending')
		ORDER BY r.expires_at
		LIMIT $2`, now, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ReservationContext, error) {
		var c ReservationContext
		err := row.Scan(&c.Folio, &c.StartsAt, &c.GuestName, &c.GuestPhone, &c.Guests, &c.TableIDs,
			&c.Zone, &c.UnitPriceMXN, &c.Occasion, &c.Notes, &c.ContactAddress, &c.ContactPhones, &c.PaidWith, &c.ExpiresAt)
		return c, err
	})
}

// ListPendingChanges devuelve los cambios de horario o mesa aún sin avisar.
func (r Repo) ListPendingChanges(ctx context.Context, limit int) ([]ChangeContext, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT c.id, c.actor, c.notify_client, c.prev_starts_at, c.prev_table_ids, c.prev_zone,
		       q.folio::text, q.starts_at, q.guest_name, COALESCE(q.phone, ''), q.guests, q.table_ids,
		       COALESCE((SELECT string_agg(DISTINCT t.zone, ' · ') FROM dining_tables t WHERE t.id = ANY(q.table_ids)), ''),
		       q.unit_price_mxn, COALESCE(q.occasion, ''), COALESCE(q.notes, ''),
		       COALESCE(sc.contact_address, ''), COALESCE(sc.contact_phones, ''), ''
		  FROM reservation_changes c
		  JOIN reservations q ON q.folio = c.folio
		  LEFT JOIN service_config sc ON sc.singleton
		 WHERE c.processed_at IS NULL AND q.status = 'confirmada'
		 ORDER BY c.created_at
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ChangeContext, error) {
		var c ChangeContext
		n := &c.Now
		err := row.Scan(&c.ID, &c.Actor, &c.NotifyClient, &c.PrevStart, &c.PrevTables, &c.PrevZone,
			&n.Folio, &n.StartsAt, &n.GuestName, &n.GuestPhone, &n.Guests, &n.TableIDs,
			&n.Zone, &n.UnitPriceMXN, &n.Occasion, &n.Notes, &n.ContactAddress, &n.ContactPhones, &n.PaidWith)
		return c, err
	})
}

func (r Repo) MarkChangeProcessed(ctx context.Context, id int64) error {
	_, err := r.Pool.Exec(ctx, `UPDATE reservation_changes SET processed_at = now() WHERE id = $1`, id)
	return err
}

func scanContexts(rows pgx.Rows) ([]ReservationContext, error) {
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ReservationContext, error) {
		var c ReservationContext
		err := row.Scan(&c.Folio, &c.StartsAt, &c.GuestName, &c.GuestPhone, &c.Guests, &c.TableIDs,
			&c.Zone, &c.UnitPriceMXN, &c.Occasion, &c.Notes, &c.ContactAddress, &c.ContactPhones, &c.PaidWith)
		return c, err
	})
}

func (r Repo) Recipients(ctx context.Context) ([]string, error) {
	var list []string
	err := r.Pool.QueryRow(ctx, `SELECT notify_phones FROM service_config WHERE singleton`).Scan(&list)
	return list, err
}

func (r Repo) Claim(ctx context.Context, folio, kind, recipient, body string, changeID int64) (int64, bool, error) {
	var id int64
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO whatsapp_notifications (folio, kind, recipient, message_body, status, attempts, change_id)
		VALUES ($1, $2, $3, $4, 'pending', 0, $5)
		ON CONFLICT (folio, kind, recipient, change_id) DO NOTHING
		RETURNING id`, folio, kind, recipient, body, changeID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return id, err == nil, err
}

// Finish guarda el resultado de un intento (el primero o un reintento manual).
func (r Repo) Finish(ctx context.Context, id int64, status, externalID, errMsg string) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE whatsapp_notifications
		SET status = $2,
		    external_id = CASE WHEN $3 <> '' THEN $3 ELSE external_id END,
		    error_message = $4,
		    attempts = attempts + 1,
		    sent_at = CASE WHEN $2 = 'sent' THEN now() ELSE sent_at END,
		    updated_at = now()
		WHERE id = $1`, id, status, externalID, errMsg)
	return err
}

const recordColumns = `SELECT wn.id, wn.folio::text, COALESCE(r.guest_name, ''), wn.kind, wn.recipient, wn.message_body,
	wn.status, wn.external_id, wn.error_message, wn.attempts, wn.sent_at, wn.created_at
	FROM whatsapp_notifications wn LEFT JOIN reservations r ON r.folio = wn.folio`

func scanRecord(row pgx.Row) (NotificationRecord, error) {
	var rec NotificationRecord
	err := row.Scan(&rec.ID, &rec.Folio, &rec.GuestName, &rec.Kind, &rec.Recipient, &rec.MessageBody,
		&rec.Status, &rec.ExternalID, &rec.ErrorMessage, &rec.Attempts, &rec.SentAt, &rec.CreatedAt)
	return rec, err
}

func (r Repo) ListRecent(ctx context.Context, limit int) ([]NotificationRecord, error) {
	rows, err := r.Pool.Query(ctx, recordColumns+` ORDER BY wn.created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (NotificationRecord, error) { return scanRecord(row) })
}

func (r Repo) GetByID(ctx context.Context, id int64) (NotificationRecord, error) {
	return scanRecord(r.Pool.QueryRow(ctx, recordColumns+` WHERE wn.id = $1`, id))
}

func (r Repo) ReadSettings(ctx context.Context) (Settings, error) {
	var s Settings
	err := r.Pool.QueryRow(ctx, `SELECT notify_phones, bot_phone, demo_payments FROM service_config WHERE singleton`).
		Scan(&s.Recipients, &s.BotPhone, &s.Demo)
	return s, err
}

func (r Repo) SaveSettings(ctx context.Context, actor string, s Settings) error {
	return pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		// whatsapp_phone queda igual al primer destinatario por compatibilidad.
		first := ""
		if len(s.Recipients) > 0 {
			first = s.Recipients[0]
		}
		if _, err := tx.Exec(ctx, `UPDATE service_config SET notify_phones = $1, bot_phone = $2, demo_payments = $3, whatsapp_phone = $4 WHERE singleton`,
			s.Recipients, s.BotPhone, s.Demo, first); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor, "configurar_whatsapp", "service_config",
			fmt.Sprintf("destinatarios=%s bot=%s demo=%t", strings.Join(s.Recipients, ","), s.BotPhone, s.Demo))
	})
}
