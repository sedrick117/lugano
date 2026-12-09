package payments

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
	"time"
)

type Finder interface {
	PaymentIDs(context.Context, string) ([]string, error)
}

func (s Service) Reconcile(ctx context.Context, f Finder, ref string) error {
	ids, err := f.PaymentIDs(ctx, ref)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err = s.Sync(ctx, id, ref); err != nil {
			return err
		}
	}
	return nil
}
func (s Service) Poll(ctx context.Context, repo Repo, closer interface {
	Expire(context.Context, string) error
}) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rows, err := repo.Pool.Query(ctx, `SELECT folio::text, stripe_session_id, expires_at<=now() FROM reservations WHERE stripe_session_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM payments WHERE payments.id=stripe_session_id AND payments.status IN ('expired','rejected')) AND status IN ('apartado','vencido','rechazada') AND expires_at>now()-interval '1 day' ORDER BY expires_at DESC`)
			if err != nil {
				log.Print("Conciliación: ", err)
				continue
			}
			refs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct {
				Folio, SessionID string
				Expired          bool
			}])
			if err != nil {
				log.Print(err)
				continue
			}
			for _, ref := range refs {
				if ref.Expired {
					if e := closer.Expire(ctx, ref.SessionID); e != nil {
						log.Print(e)
					}
				}
				if err = s.Sync(ctx, ref.SessionID, ref.Folio); err != nil {
					log.Print("Conciliación: ", err)
				}
			}
		}
	}
}
