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
func (r Repository) Reserve(ctx context.Context, in Input, start time.Time, count int) (Hold, error) {
	var hold Hold
	err := pgx.BeginTxFunc(ctx, r.Pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		// Lock in a stable order, then read availability in a fresh READ COMMITTED snapshot.
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		cfg,err:=ReadConfig(ctx,tx);if err!=nil{return err}
 rows, err := tx.Query(ctx, freeTables+" ORDER BY id LIMIT $2", start, count)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[int16])
		if err != nil {
			return err
		}
		if len(ids) != count {
			return ErrFull
		}
		return tx.QueryRow(ctx, `INSERT INTO reservations(folio,starts_at,guest_name,guests,table_ids,unit_price_mxn,expires_at,phone,occasion,notes)
 VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,least(clock_timestamp()+$9::int*interval '1 minute',$1),$6,$7,$8)
 RETURNING folio::text,starts_at,guests,cardinality(table_ids),unit_price_mxn*cardinality(table_ids),expires_at`, start, in.Name, in.Guests, ids,cfg.Unit,in.Phone,in.Occasion,in.Notes,cfg.Minutes).Scan(&hold.Folio, &hold.Starts, &hold.Guests, &hold.Tables, &hold.Total, &hold.Expires)
	})
	return hold, err
}
