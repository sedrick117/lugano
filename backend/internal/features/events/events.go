package events

import (
	"context"
	"encoding/json"
	"errors"
	"lugano/internal/platform/auth"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalid  = errors.New("Revisa los datos del evento.")
	ErrNotFound = errors.New("No encontramos el evento.")
	ErrConflict = errors.New("Algunas mesas ya están ocupadas en ese horario.")
)

type EventContent struct {
	ID             string   `json:"id"`
	IsoDate        string   `json:"isoDate"`
	Image          string   `json:"image"`
	ImageAlt       string   `json:"imageAlt"`
	DateLabel      string   `json:"dateLabel"`
	TimeLabel      string   `json:"timeLabel"`
	Title          string   `json:"title"`
	Zone           string   `json:"zone"`
	Capacity       string   `json:"capacity"`
	Description    string   `json:"description"`
	Details        []string `json:"details"`
	Recommendation string   `json:"recommendation"`
}

type AdminEvent struct {
	ID        string       `json:"id"`
	Published bool         `json:"published"`
	Content   EventContent `json:"content"`
}

type EventInput struct {
	EventContent
	Published bool `json:"published"`
}

var spanishMonths = [...]string{
	"", "enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}
var spanishWeekdays = [...]string{
	"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado",
}

func formatSpanishDateLabel(iso string) string {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return spanishWeekdays[t.Weekday()] + " " + t.Format("2") + " de " + spanishMonths[t.Month()] + " de " + t.Format("2006")
}

func normalizeEvent(in EventInput, id string) (EventContent, error) {
	c := in.EventContent
	c.ID = id
	c.IsoDate = strings.TrimSpace(c.IsoDate)
	c.Image = strings.TrimSpace(c.Image)
	c.ImageAlt = strings.TrimSpace(c.ImageAlt)
	c.DateLabel = strings.TrimSpace(c.DateLabel)
	c.TimeLabel = strings.TrimSpace(c.TimeLabel)
	c.Title = strings.TrimSpace(c.Title)
	c.Zone = strings.TrimSpace(c.Zone)
	c.Capacity = strings.TrimSpace(c.Capacity)
	c.Description = strings.TrimSpace(c.Description)
	c.Recommendation = strings.TrimSpace(c.Recommendation)

	if _, err := time.Parse("2006-01-02", c.IsoDate); err != nil {
		return c, ErrInvalid
	}
	if c.Title == "" || utf8.RuneCountInString(c.Title) > 140 || c.Description == "" || utf8.RuneCountInString(c.Description) > 400 {
		return c, ErrInvalid
	}
	if c.DateLabel == "" {
		c.DateLabel = formatSpanishDateLabel(c.IsoDate)
	}
	if c.TimeLabel == "" {
		c.TimeLabel = "7:00 p. m. – 10:00 p. m."
	}
	if c.Zone == "" {
		c.Zone = "Salón principal"
	}
	if c.Capacity == "" {
		c.Capacity = "Cupo limitado"
	}
	if c.Image == "" {
		c.Image = "/lugano-salon.jpg"
	}
	if !strings.HasPrefix(c.Image, "/") && !strings.HasPrefix(c.Image, "https://") {
		return c, ErrInvalid
	}
	if c.ImageAlt == "" {
		c.ImageAlt = c.Title + " en Restaurante Lugano"
	}
	cleanDetails := make([]string, 0, len(c.Details))
	for _, d := range c.Details {
		d = strings.TrimSpace(d)
		if d != "" {
			cleanDetails = append(cleanDetails, d)
		}
	}
	if len(cleanDetails) == 0 {
		cleanDetails = []string{"Menú de la casa y atención en salón"}
	}
	c.Details = cleanDetails
	return c, nil
}

func ListPublished(ctx context.Context, pool *pgxpool.Pool) ([]EventContent, error) {
	rows, err := pool.Query(ctx, `SELECT id::text, content FROM public_events WHERE published = true ORDER BY coalesce(content->>'isoDate', '') ASC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]EventContent, 0)
	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var c EventContent
		if err := json.Unmarshal(raw, &c); err != nil {
			continue
		}
		if c.ID == "" {
			c.ID = id
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func ListAll(ctx context.Context, pool *pgxpool.Pool) ([]AdminEvent, error) {
	rows, err := pool.Query(ctx, `SELECT id::text, published, content FROM public_events ORDER BY coalesce(content->>'isoDate', '') ASC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AdminEvent, 0)
	for rows.Next() {
		var ev AdminEvent
		var raw []byte
		if err := rows.Scan(&ev.ID, &ev.Published, &raw); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &ev.Content)
		if ev.Content.ID == "" {
			ev.Content.ID = ev.ID
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func CreateEvent(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, in EventInput) (AdminEvent, error) {
	id := uuid.NewString()
	content, err := normalizeEvent(in, id)
	if err != nil {
		return AdminEvent{}, err
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return AdminEvent{}, err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO public_events(id, content, published, updated_at) VALUES($1, $2, $3, now())`, id, raw, in.Published); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "crear_evento", id, content.Title)
	})
	if err != nil {
		return AdminEvent{}, err
	}
	return AdminEvent{ID: id, Published: in.Published, Content: content}, nil
}

func UpdateEvent(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, id string, in EventInput) (AdminEvent, error) {
	if _, err := uuid.Parse(id); err != nil {
		return AdminEvent{}, ErrNotFound
	}
	content, err := normalizeEvent(in, id)
	if err != nil {
		return AdminEvent{}, err
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return AdminEvent{}, err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE public_events SET content=$2, published=$3, updated_at=now() WHERE id=$1`, id, raw, in.Published)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "editar_evento", id, content.Title)
	})
	if err != nil {
		return AdminEvent{}, err
	}
	return AdminEvent{ID: id, Published: in.Published, Content: content}, nil
}

func SetPublished(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, id string, published bool) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE public_events SET published=$2, updated_at=now() WHERE id=$1`, id, published)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		action := "ocultar_evento"
		if published {
			action = "publicar_evento"
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, action, id, "")
	})
}

func DeleteEvent(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM public_events WHERE id=$1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "eliminar_evento", id, "")
	})
}
