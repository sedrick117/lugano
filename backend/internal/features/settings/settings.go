package settings

import (
	"context"
	"errors"
	"fmt"
	"lugano/internal/platform/auth"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalid  = errors.New("Revisa los datos ingresados.")
	ErrNotFound = errors.New("No encontramos el registro solicitado.")
	ErrConflict = errors.New("No se puede completar porque existen registros activos relacionados.")
)

var hourRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

type PublicConfig struct {
	Tarifa          int      `json:"tarifa"`
	VigenciaMinutos int      `json:"vigenciaMinutos"`
	Horarios        []string `json:"horarios"`
	Politica        string   `json:"politica"`
	Direccion       string   `json:"direccion"`
	Telefonos       string   `json:"telefonos"`
	Instagram       string   `json:"instagram"`
}

type AdminConfig struct {
	PublicConfig
	WhatsAppPhone string `json:"whatsappTelefono"`
	StripeActivo  bool   `json:"stripeActivo"`
	WebhookActivo bool   `json:"webhookActivo"`
}

type Table struct {
	ID     int16  `json:"id"`
	Zona   string `json:"zona"`
	Sillas int16  `json:"sillas"`
	Forma  string `json:"forma"`
	X      *int16 `json:"x"`
	Y      *int16 `json:"y"`
}

// ErrSeatsInUse evita quitar sillas a una mesa con una reservación vigente más grande.
var ErrSeatsInUse = errors.New("Hay una reservación vigente en esa mesa con más personas que las sillas nuevas.")

type AuditEntry struct {
	ID        int64     `json:"id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"accion"`
	Reference string    `json:"referencia"`
	Detail    string    `json:"detalle"`
	CreatedAt time.Time `json:"fecha"`
}

func ReadPublicConfig(ctx context.Context, pool *pgxpool.Pool) (PublicConfig, error) {
	var c PublicConfig
	err := pool.QueryRow(ctx,
		`SELECT unit, minutes, hours, policy, contact_address, contact_phones, instagram_handle
		 FROM service_config WHERE singleton`,
	).Scan(&c.Tarifa, &c.VigenciaMinutos, &c.Horarios, &c.Politica, &c.Direccion, &c.Telefonos, &c.Instagram)
	return c, err
}

func ReadAdminConfig(ctx context.Context, pool *pgxpool.Pool, stripeActive, webhookActive bool) (AdminConfig, error) {
	var c AdminConfig
	c.StripeActivo = stripeActive
	c.WebhookActivo = webhookActive
	err := pool.QueryRow(ctx,
		`SELECT unit, minutes, hours, policy, contact_address, contact_phones, instagram_handle, whatsapp_phone
		 FROM service_config WHERE singleton`,
	).Scan(&c.Tarifa, &c.VigenciaMinutos, &c.Horarios, &c.Politica, &c.Direccion, &c.Telefonos, &c.Instagram, &c.WhatsAppPhone)
	return c, err
}

type ConfigInput struct {
	Tarifa          int      `json:"tarifa"`
	VigenciaMinutos int      `json:"vigenciaMinutos"`
	Horarios        []string `json:"horarios"`
	Politica        string   `json:"politica"`
	Direccion       string   `json:"direccion"`
	Telefonos       string   `json:"telefonos"`
	Instagram       string   `json:"instagram"`
	WhatsAppPhone   string   `json:"whatsappTelefono"`
}

func UpdateConfig(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, in ConfigInput) (AdminConfig, error) {
	if in.Tarifa < 1 || in.Tarifa > 50000 || in.VigenciaMinutos < 1 || in.VigenciaMinutos > 60 {
		return AdminConfig{}, ErrInvalid
	}
	in.Politica = strings.TrimSpace(in.Politica)
	in.Direccion = strings.TrimSpace(in.Direccion)
	in.Telefonos = strings.TrimSpace(in.Telefonos)
	in.Instagram = strings.TrimSpace(in.Instagram)
	in.WhatsAppPhone = strings.TrimSpace(in.WhatsAppPhone)
	if in.Politica == "" || utf8.RuneCountInString(in.Politica) > 500 ||
		in.Direccion == "" || utf8.RuneCountInString(in.Direccion) > 200 ||
		in.Telefonos == "" || utf8.RuneCountInString(in.Telefonos) > 160 ||
		in.Instagram == "" || utf8.RuneCountInString(in.Instagram) > 60 ||
		utf8.RuneCountInString(in.WhatsAppPhone) > 30 {
		return AdminConfig{}, ErrInvalid
	}

	seen := make(map[string]bool, len(in.Horarios))
	hours := make([]string, 0, len(in.Horarios))
	for _, h := range in.Horarios {
		h = strings.TrimSpace(h)
		if !hourRe.MatchString(h) {
			return AdminConfig{}, ErrInvalid
		}
		if !seen[h] {
			seen[h] = true
			hours = append(hours, h)
		}
	}
	if len(hours) == 0 || len(hours) > 12 {
		return AdminConfig{}, ErrInvalid
	}
	slices.Sort(hours)

	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE service_config
			 SET unit=$1, minutes=$2, hours=$3, policy=$4, contact_address=$5, contact_phones=$6, instagram_handle=$7, whatsapp_phone=$8
			 WHERE singleton`,
			in.Tarifa, in.VigenciaMinutos, hours, in.Politica, in.Direccion, in.Telefonos, in.Instagram, in.WhatsAppPhone,
		); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "actualizar_configuracion", "service_config", fmt.Sprintf("tarifa=%d vigencia=%d horarios=%v", in.Tarifa, in.VigenciaMinutos, hours))
	})
	if err != nil {
		return AdminConfig{}, err
	}
	return AdminConfig{
		PublicConfig: PublicConfig{
			Tarifa:          in.Tarifa,
			VigenciaMinutos: in.VigenciaMinutos,
			Horarios:        hours,
			Politica:        in.Politica,
			Direccion:       in.Direccion,
			Telefonos:       in.Telefonos,
			Instagram:       in.Instagram,
		},
		WhatsAppPhone: in.WhatsAppPhone,
	}, nil
}

func ListTables(ctx context.Context, pool *pgxpool.Pool) ([]Table, error) {
	rows, err := pool.Query(ctx, `SELECT id, zone, seats, shape, pos_x, pos_y FROM dining_tables ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Table, 0)
	for rows.Next() {
		var t Table
		if err := rows.Scan(&t.ID, &t.Zona, &t.Sillas, &t.Forma, &t.X, &t.Y); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

var tableShapes = map[string]bool{"cuadrada": true, "redonda": true, "larga": true}

// normalizeTable valida una mesa y completa valores por omisión.
func normalizeTable(t Table) (Table, error) {
	t.Zona = strings.TrimSpace(t.Zona)
	if t.Sillas == 0 {
		t.Sillas = 4
	}
	if t.Forma == "" {
		t.Forma = "cuadrada"
	}
	if t.ID < 1 || t.ID > 200 || t.Zona == "" || utf8.RuneCountInString(t.Zona) > 60 || t.Sillas < 1 || t.Sillas > 12 || !tableShapes[t.Forma] {
		return Table{}, ErrInvalid
	}
	if (t.X == nil) != (t.Y == nil) || (t.X != nil && (*t.X < 0 || *t.X > 7 || *t.Y < 0 || *t.Y > 5)) {
		return Table{}, ErrInvalid
	}
	return t, nil
}

func describeTable(t Table) string {
	return fmt.Sprintf("%s · %d sillas · %s", t.Zona, t.Sillas, t.Forma)
}

func AddTable(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, in Table) (Table, error) {
	t, err := normalizeTable(in)
	if err != nil {
		return Table{}, err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM dining_tables WHERE id=$1)`, t.ID).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrConflict
		}
		if _, err := tx.Exec(ctx, `INSERT INTO dining_tables(id, zone, seats, shape, pos_x, pos_y) VALUES($1,$2,$3,$4,$5,$6)`, t.ID, t.Zona, t.Sillas, t.Forma, t.X, t.Y); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "agregar_mesa", fmt.Sprintf("mesa-%d", t.ID), describeTable(t))
	})
	return t, err
}

// UpdateTable cambia zona, sillas, forma o posición de una mesa. Si hay
// reservaciones vigentes en esa mesa con más personas que las sillas nuevas,
// el cambio se rechaza.
func UpdateTable(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, in Table) (Table, error) {
	t, err := normalizeTable(in)
	if err != nil {
		return Table{}, err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var short bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(
			SELECT 1 FROM reservations r
			WHERE $1 = ANY(r.table_ids) AND r.starts_at > now() - interval '3 hours'
			  AND (r.status = 'confirmada' OR (r.status = 'apartado' AND r.expires_at > now()))
			  AND r.guests > (SELECT COALESCE(sum(CASE WHEN d.id = $1 THEN $2 ELSE d.seats END), 0) FROM dining_tables d WHERE d.id = ANY(r.table_ids))
		)`, t.ID, t.Sillas).Scan(&short); err != nil {
			return err
		}
		if short {
			return ErrSeatsInUse
		}
		tag, err := tx.Exec(ctx, `UPDATE dining_tables SET zone=$2, seats=$3, shape=$4, pos_x=$5, pos_y=$6 WHERE id=$1`, t.ID, t.Zona, t.Sillas, t.Forma, t.X, t.Y)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "editar_mesa", fmt.Sprintf("mesa-%d", t.ID), describeTable(t))
	})
	return t, err
}

func DeleteTable(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, id int16) error {
	if id < 1 {
		return ErrInvalid
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT id FROM dining_tables ORDER BY id FOR UPDATE`); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM dining_tables`).Scan(&count); err != nil {
			return err
		}
		if count <= 1 {
			return ErrConflict
		}
		var busy bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(
			SELECT 1 FROM reservations
			WHERE $1 = ANY(table_ids)
			  AND starts_at > now() - interval '3 hours'
			  AND (status = 'confirmada' OR (status = 'apartado' AND expires_at > now()))
		) OR EXISTS(
			SELECT 1 FROM table_blocks
			WHERE $1 = ANY(table_ids) AND starts_at > now() - interval '3 hours'
		)`, id).Scan(&busy); err != nil {
			return err
		}
		if busy {
			return ErrConflict
		}
		tag, err := tx.Exec(ctx, `DELETE FROM dining_tables WHERE id=$1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "eliminar_mesa", fmt.Sprintf("mesa-%d", id), "")
	})
}

func ListAudit(ctx context.Context, pool *pgxpool.Pool) ([]AuditEntry, error) {
	rows, err := pool.Query(ctx, `SELECT id, actor, action, reference, detail, created_at FROM operations_log ORDER BY id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AuditEntry, 0)
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Actor, &e.Action, &e.Reference, &e.Detail, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
