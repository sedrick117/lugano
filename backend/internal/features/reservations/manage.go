package reservations

import (
	"context"
	"errors"
	"fmt"
	"lugano/internal/platform/auth"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EditInput son los datos del cliente que el panel puede corregir.
type EditInput struct {
	Name     string `json:"nombre"`
	Phone    string `json:"telefono"`
	Guests   int    `json:"personas"`
	Occasion string `json:"ocasion"`
	Notes    string `json:"notas"`
}

var ErrTablesChange = errors.New("No caben tantas personas en las sillas de sus mesas. Cambia las mesas primero o crea una reservación nueva.")

// ErrNotEnoughSeats indica que las mesas elegidas no tienen sillas para todo el grupo.
var ErrNotEnoughSeats = errors.New("Las mesas elegidas no tienen sillas suficientes para el grupo.")

// Edit corrige nombre, teléfono, personas, ocasión y notas. Las personas solo
// cambian si caben en las mismas mesas, para no alterar el importe pactado.
func (s Service) Edit(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, folio string, in EditInput) error {
	if _, err := uuid.Parse(folio); err != nil {
		return ErrNotFound
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Occasion = strings.TrimSpace(in.Occasion)
	in.Notes = strings.TrimSpace(in.Notes)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 80 || utf8.RuneCountInString(in.Occasion) > 60 ||
		utf8.RuneCountInString(in.Notes) > 500 || in.Guests < 1 || in.Guests > 24 {
		return ErrInvalid
	}
	phone, err := normalizePhone(in.Phone)
	if err != nil {
		return err
	}
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var seats int
		var quote bool
		err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT sum(t.seats) FROM dining_tables t WHERE t.id = ANY(r.table_ids)), 0), r.quote_id IS NOT NULL
 FROM reservations r WHERE r.folio=$1 FOR UPDATE OF r`, folio).Scan(&seats, &quote)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !quote && (in.Guests > 12 || in.Guests > seats) {
			return ErrTablesChange
		}
		if _, err := tx.Exec(ctx, `UPDATE reservations SET guest_name=$2, phone=$3, guests=$4, occasion=$5, notes=$6 WHERE folio=$1`,
			folio, in.Name, phone, in.Guests, in.Occasion, in.Notes); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "editar_reservacion", folio, fmt.Sprintf("%s · %d personas", in.Name, in.Guests))
	})
}

// Delete borra la reservación con sus pagos y avisos. Solo el dueño puede
// hacerlo; queda registrado en la bitácora con el nombre y la fecha.
func (s Service) Delete(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, folio string) error {
	if actor.Rol != "dueno" {
		return ErrForbidden
	}
	if _, err := uuid.Parse(folio); err != nil {
		return ErrNotFound
	}
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var name, status string
		var guests int
		err := tx.QueryRow(ctx, `SELECT guest_name, status, guests FROM reservations WHERE folio=$1 FOR UPDATE`, folio).Scan(&name, &status, &guests)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		for _, q := range []string{
			`DELETE FROM whatsapp_notifications WHERE folio=$1`,
			`DELETE FROM owner_alerts WHERE folio=$1`,
			`DELETE FROM payments WHERE folio=$1`,
			`DELETE FROM reservations WHERE folio=$1`,
		} {
			if _, err := tx.Exec(ctx, q, folio); err != nil {
				return err
			}
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "eliminar_reservacion", folio, fmt.Sprintf("%s · %d personas · %s", name, guests, status))
	})
}
