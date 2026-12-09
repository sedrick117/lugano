package reservations

import (
	"context"
	"errors"
	"lugano/internal/platform/auth"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var shortCode = regexp.MustCompile(`^[0-9a-fA-F]{8}$`)
var folioInCode = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

// Resultados posibles al escanear un ticket.
const (
	CheckinOK       = "ok"        // entrada registrada ahora
	CheckinUsed     = "usado"     // el QR ya se usó antes: no vuelve a servir
	CheckinOtherDay = "otro_dia"  // la reservación es de otra fecha
	CheckinInvalid  = "no_valido" // no está pagada o fue cancelada
	CheckinUnknown  = "no_existe" // el código no corresponde a un folio
)

type CheckinResult struct {
	Result   string     `json:"resultado"`
	Folio    string     `json:"folio,omitempty"`
	Name     string     `json:"nombre,omitempty"`
	Guests   int        `json:"personas,omitempty"`
	Tables   []int16    `json:"mesas,omitempty"`
	Starts   *time.Time `json:"inicio,omitempty"`
	Status   string     `json:"estado,omitempty"`
	Arrived  *time.Time `json:"llegada,omitempty"`
	By       string     `json:"registradoPor,omitempty"`
	Occasion string     `json:"ocasion,omitempty"`
	Notes    string     `json:"notas,omitempty"`
}

// FolioFromCode acepta el contenido del QR (el enlace del ticket) o el folio escrito a mano.
func FolioFromCode(code string) string {
	return strings.ToLower(folioInCode.FindString(code))
}

// CheckIn registra la entrada de un ticket una sola vez. Un segundo escaneo
// devuelve "usado" con la hora del primero. Con force se acepta un ticket de
// otro día (por ejemplo, un cliente que llega pasada la medianoche).
func (s Service) CheckIn(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, code string, force bool) (CheckinResult, error) {
	folio := FolioFromCode(code)
	if short := strings.TrimSpace(code); folio == "" && shortCode.MatchString(short) {
		// Folio corto impreso en el ticket: se acepta solo si no es ambiguo.
		rows, err := pool.Query(ctx, `SELECT folio::text FROM reservations WHERE folio::text LIKE $1 || '%' LIMIT 2`, strings.ToLower(short))
		if err != nil {
			return CheckinResult{}, err
		}
		matches, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return CheckinResult{}, err
		}
		if len(matches) == 1 {
			folio = matches[0]
		}
	}
	if folio == "" {
		return CheckinResult{Result: CheckinUnknown}, nil
	}
	var res CheckinResult
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var starts time.Time
		err := tx.QueryRow(ctx, `SELECT folio::text, guest_name, guests, table_ids, starts_at,
			CASE WHEN status='apartado' AND expires_at<=now() THEN 'vencido' ELSE status END,
			arrived_at, checkin_by, coalesce(occasion,''), coalesce(notes,'')
			FROM reservations WHERE folio=$1 FOR UPDATE`, folio).
			Scan(&res.Folio, &res.Name, &res.Guests, &res.Tables, &starts, &res.Status, &res.Arrived, &res.By, &res.Occasion, &res.Notes)
		if errors.Is(err, pgx.ErrNoRows) {
			res = CheckinResult{Result: CheckinUnknown}
			return nil
		}
		if err != nil {
			return err
		}
		res.Starts = &starts
		switch {
		case res.Arrived != nil:
			res.Result = CheckinUsed
			return nil
		case res.Status != "confirmada":
			res.Result = CheckinInvalid
			return nil
		case !force && starts.In(s.Zone).Format("2006-01-02") != s.Now().In(s.Zone).Format("2006-01-02"):
			res.Result = CheckinOtherDay
			return nil
		}
		now := s.Now()
		if _, err := tx.Exec(ctx, `UPDATE reservations SET arrived_at=$2, checkin_by=$3 WHERE folio=$1`, folio, now, actor.Usuario); err != nil {
			return err
		}
		res.Result, res.Arrived, res.By = CheckinOK, &now, actor.Usuario
		return auth.LogOperation(ctx, tx, actor.Usuario, "registrar_entrada_qr", folio, res.Name)
	})
	return res, err
}
