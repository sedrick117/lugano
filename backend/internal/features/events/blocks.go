package events

import (
	"context"
	"fmt"
	"lugano/internal/features/reservations"
	"lugano/internal/platform/auth"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Block struct {
	ID        string    `json:"id"`
	Title     string    `json:"titulo"`
	StartsAt  time.Time `json:"inicio"`
	Tables    []int16   `json:"mesas"`
	Notes     string    `json:"notas"`
	CreatedBy string    `json:"creadoPor"`
	CreatedAt time.Time `json:"creadoEn"`
}

type BlockInput struct {
	Title string  `json:"titulo"`
	Day   string  `json:"fecha"`
	Hour  string  `json:"hora"`
	Zone  string  `json:"zona"`
	Tables []int16 `json:"mesas"`
	Notes string  `json:"notas"`
}

func ListBlocks(ctx context.Context, pool *pgxpool.Pool) ([]Block, error) {
	rows, err := pool.Query(ctx, `SELECT id::text, title, starts_at, table_ids, notes, created_by, created_at FROM table_blocks ORDER BY starts_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Block, 0)
	for rows.Next() {
		var b Block
		if err := rows.Scan(&b.ID, &b.Title, &b.StartsAt, &b.Tables, &b.Notes, &b.CreatedBy, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func CreateBlock(ctx context.Context, pool *pgxpool.Pool, zone *time.Location, now func() time.Time, actor auth.SessionUser, in BlockInput) (Block, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Zone = strings.TrimSpace(in.Zone)
	in.Notes = strings.TrimSpace(in.Notes)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 140 || utf8.RuneCountInString(in.Notes) > 400 {
		return Block{}, ErrInvalid
	}
	cfg, err := reservations.ReadConfig(ctx, pool)
	if err != nil {
		return Block{}, err
	}
	if _, err := time.Parse("2006-01-02", in.Day); err != nil || !slices.Contains(cfg.Hours, in.Hour) {
		return Block{}, ErrInvalid
	}
	start, err := time.ParseInLocation("2006-01-02 15:04", in.Day+" "+in.Hour, zone)
	if err != nil || !start.After(now()) {
		return Block{}, ErrInvalid
	}

	var created Block
	err = pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		var ids []int16
		if in.Zone != "" {
			rows, err := tx.Query(ctx, `SELECT id FROM dining_tables WHERE zone = $1 ORDER BY id`, in.Zone)
			if err != nil {
				return err
			}
			ids, err = pgx.CollectRows(rows, pgx.RowTo[int16])
			if err != nil {
				return err
			}
		} else {
			seen := make(map[int16]bool, len(in.Tables))
			for _, id := range in.Tables {
				if id > 0 && !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
			slices.Sort(ids)
		}
		if len(ids) == 0 {
			return ErrInvalid
		}
		var validCount int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM dining_tables WHERE id = ANY($1::smallint[])`, ids).Scan(&validCount); err != nil {
			return err
		}
		if validCount != len(ids) {
			return ErrInvalid
		}
		var busy bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(
			SELECT 1 FROM reservations r
			WHERE r.starts_at = $1
			  AND (r.status = 'confirmada' OR (r.status = 'apartado' AND r.expires_at > clock_timestamp()))
			  AND r.table_ids && $2::smallint[]
		) OR EXISTS(
			SELECT 1 FROM table_blocks b
			WHERE b.starts_at = $1 AND b.table_ids && $2::smallint[]
		)`, start, ids).Scan(&busy); err != nil {
			return err
		}
		if busy {
			return ErrConflict
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO table_blocks(title, starts_at, table_ids, notes, created_by)
			 VALUES($1, $2, $3, $4, $5)
			 RETURNING id::text, title, starts_at, table_ids, notes, created_by, created_at`,
			in.Title, start, ids, in.Notes, actor.Usuario,
		).Scan(&created.ID, &created.Title, &created.StartsAt, &created.Tables, &created.Notes, &created.CreatedBy, &created.CreatedAt); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "crear_bloqueo", created.ID, fmt.Sprintf("%s %s mesas=%v", in.Day, in.Hour, ids))
	})
	return created, err
}

func DeleteBlock(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM table_blocks WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "eliminar_bloqueo", id, "")
	})
}
