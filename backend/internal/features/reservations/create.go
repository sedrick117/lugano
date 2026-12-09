package reservations

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"
)

type Input struct {
	Day      string `json:"fecha"`
	Hour     string `json:"hora"`
	Name     string `json:"nombre"`
	Phone    string `json:"telefono"`
	Guests   int    `json:"personas"`
	Occasion string `json:"ocasion"`
	Notes    string `json:"notas"`
	// Tables son las mesas que el cliente eligió en el mapa (opcional).
	Tables []int16 `json:"mesas"`
}

func (s Service) Create(ctx context.Context, in Input) (Hold, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Occasion = strings.TrimSpace(in.Occasion)
	in.Notes = strings.TrimSpace(in.Notes)
	cfg, err := s.config(ctx)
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
	return s.Store.Reserve(ctx, in, start, in.Guests)
}
