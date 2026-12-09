package reservations

import "context"

type Availability struct {
	Hours  []string `json:"horarios"`
	Tables int      `json:"mesas"`
	Total  int      `json:"total"`
}

func (s Service) Availability(ctx context.Context, day string, guests int) (Availability, error) {
	result := Availability{Hours: []string{}, Tables: countTables(guests)}
	if !s.validDay(day, guests) {
		return result, ErrInvalid
	}
	cfg, err := s.config(ctx)
	if err != nil {
		return result, err
	}
	result.Total = result.Tables * cfg.Unit
	for _, hour := range cfg.Hours {
		start := s.start(day, hour)
		if !start.After(s.Now()) {
			continue
		}
		floor, err := s.Store.Floor(ctx, start)
		if err != nil {
			return result, err
		}
		if SuggestTables(floor, guests) != nil {
			result.Hours = append(result.Hours, hour)
		}
	}
	return result, nil
}

// DailySlotCount is the number of non-overlapping sittings in the demo schedule.
func DailySlotCount() int { return len(hours) }

const SittingMinutes = 120
