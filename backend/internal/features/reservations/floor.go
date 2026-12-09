package reservations

import (
	"context"
	"slices"
)

// FloorPlan es lo que ve el cliente en el mapa del salón para un turno.
type FloorPlan struct {
	Tables    []TableInfo `json:"mesas"`
	Suggested []int16     `json:"sugeridas"`
	Zone      string      `json:"zonaSugerida"`
	Needed    int         `json:"necesarias"`
}

// Floor arma el mapa del salón de un turno con las mesas sugeridas para el grupo.
func (s Service) Floor(ctx context.Context, day, hour string, guests int) (FloorPlan, error) {
	plan := FloorPlan{Tables: []TableInfo{}, Suggested: []int16{}, Needed: countTables(guests)}
	cfg, err := s.config(ctx)
	if err != nil {
		return plan, err
	}
	if !s.validDay(day, guests) || !slices.Contains(cfg.Hours, hour) {
		return plan, ErrInvalid
	}
	tables, err := s.Store.Floor(ctx, s.start(day, hour))
	if err != nil {
		return plan, err
	}
	plan.Tables = tables
	if ids := SuggestTables(tables, guests); ids != nil {
		plan.Suggested = ids
		plan.Needed = len(ids)
		for _, t := range tables {
			if t.ID == ids[0] {
				plan.Zone = t.Zona
			}
		}
	}
	return plan, nil
}
