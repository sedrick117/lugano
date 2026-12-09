package reservations

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Repository struct{ Pool *pgxpool.Pool }

const freeTables = `SELECT id FROM dining_tables t WHERE NOT EXISTS (
 SELECT 1 FROM reservations r WHERE r.starts_at=$1 AND (r.status='confirmada' OR (r.status='apartado' AND r.expires_at>clock_timestamp())) AND t.id=ANY(r.table_ids))
 AND NOT EXISTS (SELECT 1 FROM table_blocks b WHERE b.starts_at=$1 AND t.id=ANY(b.table_ids))`

func (r Repository) Free(ctx context.Context, start time.Time) (int, error) {
	var n int
	err := r.Pool.QueryRow(ctx, "SELECT count(*) FROM ("+freeTables+") available", start).Scan(&n)
	return n, err
}

// Floor devuelve todas las mesas con su zona y si están libres en el turno.
func (r Repository) Floor(ctx context.Context, start time.Time) ([]TableInfo, error) {
	return floorTables(ctx, r.Pool, start)
}

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func floorTables(ctx context.Context, q queryer, start time.Time) ([]TableInfo, error) {
	rows, err := q.Query(ctx, `SELECT t.id, t.zone, t.id IN (`+freeTables+`), t.seats, t.shape, t.pos_x, t.pos_y FROM dining_tables t ORDER BY t.id`, start)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (TableInfo, error) {
		var t TableInfo
		err := row.Scan(&t.ID, &t.Zona, &t.Free, &t.Seats, &t.Shape, &t.X, &t.Y)
		return t, err
	})
}

// pickTables respeta las mesas que eligió el cliente si siguen libres y
// alcanzan justo para el grupo; si no, usa la sugerencia del salón.
func pickTables(floor []TableInfo, wanted []int16, guests int) []int16 {
	if ids, ok := uniqueSortedTables(wanted); ok && validPick(floor, ids, guests) {
		return ids
	}
	return SuggestTables(floor, guests)
}

func (r Repository) Reserve(ctx context.Context, in Input, start time.Time, guests int) (Hold, error) {
	var hold Hold
	err := pgx.BeginTxFunc(ctx, r.Pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		// Lock in a stable order, then read availability in a fresh READ COMMITTED snapshot.
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		cfg, err := ReadConfig(ctx, tx)
		if err != nil {
			return err
		}
		floor, err := floorTables(ctx, tx, start)
		if err != nil {
			return err
		}
		ids := pickTables(floor, in.Tables, guests)
		if len(ids) == 0 {
			return ErrFull
		}
		return tx.QueryRow(ctx, `INSERT INTO reservations(folio,starts_at,guest_name,guests,table_ids,unit_price_mxn,expires_at,phone,occasion,notes)
 VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,least(clock_timestamp()+$9::int*interval '1 minute',$1),$6,$7,$8)
 RETURNING folio::text,starts_at,guests,cardinality(table_ids),unit_price_mxn*cardinality(table_ids),expires_at`, start, in.Name, in.Guests, ids, cfg.Unit, in.Phone, in.Occasion, in.Notes, cfg.Minutes).Scan(&hold.Folio, &hold.Starts, &hold.Guests, &hold.Tables, &hold.Total, &hold.Expires)
	})
	return hold, err
}
