package reservations

import (
	"context"
	"errors"
	"fmt"
	"lugano/internal/platform/auth"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrForbidden = errors.New("No tienes permiso para realizar esta acción.")
	ErrNotFound  = errors.New("No encontramos la reservación.")
	ErrConflict  = errors.New("La reservación no admite esta operación en su estado actual.")
)

type AdminInput struct {
	Input
	Tables      []int16 `json:"mesas"`
	CobroManual bool    `json:"cobroManual"`
	Metodo      string  `json:"metodo"`
	Referencia  string  `json:"referencia"`
}

func uniqueSortedTables(ids []int16) ([]int16, bool) {
	if len(ids) == 0 {
		return nil, false
	}
	seen := make(map[int16]bool, len(ids))
	out := make([]int16, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			return nil, false
		}
		seen[id] = true
		out = append(out, id)
	}
	slices.Sort(out)
	return out, true
}

func checkTablesExistAndFree(ctx context.Context, tx pgx.Tx, start time.Time, excludeFolio string, ids []int16) (bool, error) {
	var validCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM dining_tables WHERE id = ANY($1::smallint[])`, ids).Scan(&validCount); err != nil {
		return false, err
	}
	if validCount != len(ids) {
		return false, ErrInvalid
	}
	var busy bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM reservations r
		WHERE r.starts_at = $1
		  AND ($2 = '' OR r.folio::text <> $2)
		  AND (r.status = 'confirmada' OR (r.status = 'apartado' AND r.expires_at > clock_timestamp()))
		  AND r.table_ids && $3::smallint[]
	) OR EXISTS (
		SELECT 1 FROM table_blocks b
		WHERE b.starts_at = $1 AND b.table_ids && $3::smallint[]
	)`, start, excludeFolio, ids).Scan(&busy)
	return !busy, err
}

func (s Service) AdminCreate(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, in AdminInput) (Hold, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Occasion = strings.TrimSpace(in.Occasion)
	if in.Occasion == "" {
		in.Occasion = "regular"
	}
	in.Notes = strings.TrimSpace(in.Notes)
	in.Metodo = strings.ToLower(strings.TrimSpace(in.Metodo))
	in.Referencia = strings.TrimSpace(in.Referencia)

	if in.CobroManual && actor.Rol != "dueno" && !actor.PuedeCobroManual {
		return Hold{}, ErrForbidden
	}
	if in.CobroManual {
		if in.Metodo == "" {
			in.Metodo = "efectivo"
		}
		if !slices.Contains([]string{"efectivo", "terminal", "transferencia"}, in.Metodo) || utf8.RuneCountInString(in.Referencia) > 80 {
			return Hold{}, ErrInvalid
		}
	}

	cfg, err := ReadConfig(ctx, pool)
	if err != nil {
		return Hold{}, err
	}
	if !s.validDay(in.Day, in.Guests) || !slices.Contains(cfg.Hours, in.Hour) || in.Name == "" || utf8.RuneCountInString(in.Name) > 80 {
		return Hold{}, ErrInvalid
	}
	if utf8.RuneCountInString(in.Occasion) > 60 || utf8.RuneCountInString(in.Notes) > 500 {
		return Hold{}, ErrInvalid
	}
	if strings.EqualFold(in.Occasion, "otra") && in.Notes == "" {
		return Hold{}, ErrInvalid
	}
	start := s.start(in.Day, in.Hour)
	if !start.After(s.Now()) {
		return Hold{}, ErrInvalid
	}
	phone, err := normalizePhone(in.Phone)
	if err != nil {
		return Hold{}, err
	}
	in.Phone = phone

	var chosen []int16
	if len(in.Tables) > 0 {
		var ok bool
		chosen, ok = uniqueSortedTables(in.Tables)
		if !ok {
			return Hold{}, ErrInvalid
		}
	}

	var hold Hold
	err = pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		cfg, err := ReadConfig(ctx, tx)
		if err != nil {
			return err
		}
		ids := chosen
		if len(ids) > 0 {
			ok, err := checkTablesExistAndFree(ctx, tx, start, "", ids)
			if err != nil {
				return err
			}
			if !ok {
				return ErrFull
			}
			var seats int
			if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(seats),0) FROM dining_tables WHERE id = ANY($1::smallint[])`, ids).Scan(&seats); err != nil {
				return err
			}
			if seats < in.Guests {
				return ErrNotEnoughSeats
			}
		} else {
			floor, err := floorTables(ctx, tx, start)
			if err != nil {
				return err
			}
			ids = SuggestTables(floor, in.Guests)
			if len(ids) == 0 {
				return ErrFull
			}
		}

		if in.CobroManual {
			payID := "manual_" + uuid.NewString()
			if err := tx.QueryRow(ctx, `INSERT INTO reservations(folio,starts_at,guest_name,guests,table_ids,unit_price_mxn,expires_at,status,phone,occasion,notes,confirmed_payment)
				VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$1,'confirmada',$6,$7,$8,$9)
				RETURNING folio::text,starts_at,guests,cardinality(table_ids),unit_price_mxn*cardinality(table_ids),expires_at`,
				start, in.Name, in.Guests, ids, cfg.Unit, in.Phone, in.Occasion, in.Notes, payID,
			).Scan(&hold.Folio, &hold.Starts, &hold.Guests, &hold.Tables, &hold.Total, &hold.Expires); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO payments(id,folio,status,amount,currency,approved_at,updated_at,incident,method,reference)
				 VALUES($1,$2,'approved',$3,'MXN',now(),now(),'',$4,$5)`,
				payID, hold.Folio, hold.Total, in.Metodo, in.Referencia,
			); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO owner_alerts(folio) VALUES($1) ON CONFLICT DO NOTHING`, hold.Folio); err != nil {
				return err
			}
			return auth.LogOperation(ctx, tx, actor.Usuario, "alta_manual_pagada", hold.Folio, fmt.Sprintf("%s %d MXN", in.Metodo, hold.Total))
		}

		if err := tx.QueryRow(ctx, `INSERT INTO reservations(folio,starts_at,guest_name,guests,table_ids,unit_price_mxn,expires_at,phone,occasion,notes)
			VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,least(clock_timestamp()+$9::int*interval '1 minute',$1),$6,$7,$8)
			RETURNING folio::text,starts_at,guests,cardinality(table_ids),unit_price_mxn*cardinality(table_ids),expires_at`,
			start, in.Name, in.Guests, ids, cfg.Unit, in.Phone, in.Occasion, in.Notes, cfg.Minutes,
		).Scan(&hold.Folio, &hold.Starts, &hold.Guests, &hold.Tables, &hold.Total, &hold.Expires); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "alta_manual", hold.Folio, fmt.Sprintf("mesas=%v", ids))
	})
	return hold, err
}

func (s Service) MarkArrival(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, folio string) error {
	if _, err := uuid.Parse(folio); err != nil {
		return ErrNotFound
	}
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var status string
		var arrivedAt *time.Time
		err := tx.QueryRow(ctx, `SELECT status, arrived_at FROM reservations WHERE folio = $1 FOR UPDATE`, folio).Scan(&status, &arrivedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status != "confirmada" {
			return ErrConflict
		}
		if arrivedAt != nil {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE reservations SET arrived_at = now() WHERE folio = $1`, folio); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "registrar_llegada", folio, "")
	})
}

// recordChange deja en cola el aviso de un cambio de horario o mesa. Solo las
// reservas confirmadas avisan: un apartado aún no tiene ticket.
func recordChange(ctx context.Context, tx pgx.Tx, folio, actor string, prevStart time.Time, prevTables []int16, notifyClient bool) error {
	_, err := tx.Exec(ctx, `INSERT INTO reservation_changes(folio, actor, prev_starts_at, prev_table_ids, prev_zone, notify_client)
		SELECT r.folio, $2, $3, $4::smallint[],
		       COALESCE((SELECT string_agg(DISTINCT t.zone, ' · ') FROM dining_tables t WHERE t.id = ANY($4::smallint[])), ''), $5
		  FROM reservations r
		 WHERE r.folio = $1 AND r.status = 'confirmada'
		   AND (r.starts_at <> $3 OR r.table_ids <> $4::smallint[])`, folio, actor, prevStart, prevTables, notifyClient)
	return err
}

// ChangeTables mueve la reserva a otras mesas del mismo turno. notifyClient
// decide si el cliente recibe el aviso por WhatsApp; el restaurante siempre lo recibe.
func (s Service) ChangeTables(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, folio string, tableIDs []int16, notifyClient bool) error {
	if _, err := uuid.Parse(folio); err != nil {
		return ErrNotFound
	}
	ids, ok := uniqueSortedTables(tableIDs)
	if !ok {
		return ErrInvalid
	}
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		var startsAt, expiresAt time.Time
		var status string
		var current []int16
		err := tx.QueryRow(ctx, `SELECT starts_at, expires_at, status, table_ids FROM reservations WHERE folio = $1 FOR UPDATE`, folio).
			Scan(&startsAt, &expiresAt, &status, &current)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status != "confirmada" && !(status == "apartado" && expiresAt.After(s.Now())) {
			return ErrConflict
		}
		if len(ids) != len(current) {
			return ErrInvalid
		}
		free, err := checkTablesExistAndFree(ctx, tx, startsAt, folio, ids)
		if err != nil {
			return err
		}
		if !free {
			return ErrFull
		}
		if _, err := tx.Exec(ctx, `UPDATE reservations SET table_ids = $2 WHERE folio = $1`, folio, ids); err != nil {
			return err
		}
		if err := recordChange(ctx, tx, folio, actor.Usuario, startsAt, current, notifyClient); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "cambiar_mesas", folio, fmt.Sprintf("%v -> %v", current, ids))
	})
}

// Reschedule cambia día, hora y, si hace falta, mesas. Ver ChangeTables sobre notifyClient.
func (s Service) Reschedule(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, folio, day, hour string, tableIDs []int16, notifyClient bool) error {
	if _, err := uuid.Parse(folio); err != nil {
		return ErrNotFound
	}
	cfg, err := ReadConfig(ctx, pool)
	if err != nil {
		return err
	}
	if _, err := time.Parse("2006-01-02", day); err != nil || !slices.Contains(cfg.Hours, hour) {
		return ErrInvalid
	}
	newStart := s.start(day, hour)
	if !newStart.After(s.Now()) {
		return ErrInvalid
	}
	var requested []int16
	if len(tableIDs) > 0 {
		var ok bool
		requested, ok = uniqueSortedTables(tableIDs)
		if !ok {
			return ErrInvalid
		}
	}

	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		var oldStart, expiresAt time.Time
		var status string
		var current []int16
		var arrivedAt *time.Time
		err := tx.QueryRow(ctx, `SELECT starts_at, expires_at, status, table_ids, arrived_at FROM reservations WHERE folio = $1 FOR UPDATE`, folio).
			Scan(&oldStart, &expiresAt, &status, &current, &arrivedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if arrivedAt != nil || (status != "confirmada" && !(status == "apartado" && expiresAt.After(s.Now()))) {
			return ErrConflict
		}

		// Ensure availability in the new slot first before releasing the previous slot.
		nextTables := requested
		if len(nextTables) > 0 {
			if len(nextTables) != len(current) {
				return ErrInvalid
			}
			free, err := checkTablesExistAndFree(ctx, tx, newStart, folio, nextTables)
			if err != nil {
				return err
			}
			if !free {
				return ErrFull
			}
		} else {
			sameFree, err := checkTablesExistAndFree(ctx, tx, newStart, folio, current)
			if err != nil {
				return err
			}
			if sameFree {
				nextTables = current
			} else {
				rows, err := tx.Query(ctx, `SELECT id FROM dining_tables t
					WHERE NOT EXISTS (
						SELECT 1 FROM reservations r
						WHERE r.starts_at = $1 AND r.folio::text <> $2
						  AND (r.status = 'confirmada' OR (r.status = 'apartado' AND r.expires_at > clock_timestamp()))
						  AND t.id = ANY(r.table_ids)
					) AND NOT EXISTS (
						SELECT 1 FROM table_blocks b
						WHERE b.starts_at = $1 AND t.id = ANY(b.table_ids)
					)
					ORDER BY id LIMIT $3`, newStart, folio, len(current))
				if err != nil {
					return err
				}
				nextTables, err = pgx.CollectRows(rows, pgx.RowTo[int16])
				if err != nil {
					return err
				}
				if len(nextTables) != len(current) {
					return ErrFull
				}
			}
		}

		if _, err := tx.Exec(ctx, `UPDATE reservations
			SET starts_at = $2,
			    table_ids = $3,
			    expires_at = CASE WHEN status = 'apartado' THEN least(expires_at, $2) ELSE $2 END
			WHERE folio = $1`, folio, newStart, nextTables); err != nil {
			return err
		}
		if err := recordChange(ctx, tx, folio, actor.Usuario, oldStart, current, notifyClient); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "reprogramar", folio, fmt.Sprintf("%s %s (%v)", day, hour, nextTables))
	})
}

func (s Service) Cancel(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, folio string, closer func(context.Context, string) error) error {
	if _, err := uuid.Parse(folio); err != nil {
		return ErrNotFound
	}
	var sessionID string
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `SELECT status, coalesce(stripe_session_id, '') FROM reservations WHERE folio = $1 FOR UPDATE`, folio).
			Scan(&status, &sessionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status == "cancelada" {
			sessionID = ""
			return nil
		}
		if status != "apartado" && status != "confirmada" && status != "incidencia" {
			return ErrConflict
		}
		if _, err := tx.Exec(ctx, `UPDATE reservations SET status = 'cancelada' WHERE folio = $1`, folio); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "cancelar", folio, status+" -> cancelada")
	})
	if err != nil {
		return err
	}
	if sessionID != "" && closer != nil {
		_ = closer(ctx, sessionID)
	}
	return nil
}
