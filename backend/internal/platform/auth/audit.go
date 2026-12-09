package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgconn"
)

type Execer interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

// LogOperation records an administrative or reception action in operations_log.
func LogOperation(ctx context.Context, db Execer, actor, action, reference, detail string) error {
	if actor == "" {
		actor = "sistema"
	}
	_, err := db.Exec(ctx,
		`INSERT INTO operations_log (actor, action, reference, detail) VALUES ($1, $2, $3, $4)`,
		actor, action, reference, detail,
	)
	return err
}
