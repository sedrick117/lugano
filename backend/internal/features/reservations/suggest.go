package reservations

import (
	"cmp"
	"slices"
)

// TableInfo describe una mesa del salón, su distribución y si está libre para un turno.
type TableInfo struct {
	ID    int16  `json:"id"`
	Zona  string `json:"zona"`
	Free  bool   `json:"libre"`
	Seats int    `json:"sillas"`
	Shape string `json:"forma"`
	X     *int16 `json:"x"`
	Y     *int16 `json:"y"`
}

func seatsOf(t TableInfo) int {
	if t.Seats <= 0 {
		return 4
	}
	return t.Seats
}

// maxTablesPerGroup limita cuántas mesas se juntan para un solo grupo.
const maxTablesPerGroup = 6

type pick struct {
	ids    []int16
	excess int
	spread int16
}

func (p pick) better(o *pick) bool {
	if o == nil {
		return true
	}
	if len(p.ids) != len(o.ids) {
		return len(p.ids) < len(o.ids)
	}
	if p.excess != o.excess {
		return p.excess < o.excess
	}
	return p.spread < o.spread
}

// bestCombo busca, entre las mesas dadas, la combinación con menos mesas que
// sume al menos guests sillas; en empate, la que deja menos sillas vacías y
// luego la de números más cercanos.
func bestCombo(tables []TableInfo, guests int) *pick {
	slices.SortFunc(tables, func(a, b TableInfo) int { return cmp.Compare(a.ID, b.ID) })
	total := 0
	for _, t := range tables {
		total += seatsOf(t)
	}
	if total < guests {
		return nil
	}
	n := len(tables)
	for k := 1; k <= min(n, maxTablesPerGroup); k++ {
		if combos(n, k) > 20000 {
			break
		}
		var best *pick
		idx := make([]int, k)
		var walk func(pos, from, seats int)
		walk = func(pos, from, seats int) {
			if pos == k {
				if seats < guests {
					return
				}
				ids := make([]int16, k)
				for i, j := range idx {
					ids[i] = tables[j].ID
				}
				p := pick{ids: ids, excess: seats - guests, spread: ids[k-1] - ids[0]}
				if p.better(best) {
					best = &p
				}
				return
			}
			for j := from; j <= n-(k-pos); j++ {
				idx[pos] = j
				walk(pos+1, j+1, seats+seatsOf(tables[j]))
			}
		}
		walk(0, 0, 0)
		if best != nil {
			return best
		}
	}
	// Demasiadas mesas para revisar todas las combinaciones: se toman las más grandes.
	byseats := slices.Clone(tables)
	slices.SortStableFunc(byseats, func(a, b TableInfo) int { return cmp.Compare(seatsOf(b), seatsOf(a)) })
	var ids []int16
	seats := 0
	for _, t := range byseats {
		if seats >= guests || len(ids) == maxTablesPerGroup {
			break
		}
		ids = append(ids, t.ID)
		seats += seatsOf(t)
	}
	if seats < guests {
		return nil
	}
	slices.Sort(ids)
	return &pick{ids: ids, excess: seats - guests, spread: ids[len(ids)-1] - ids[0]}
}

func combos(n, k int) int {
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - k + i) / i
		if r > 1_000_000 {
			return r
		}
	}
	return r
}

// SuggestTables elige mesas libres para un grupo de guests personas según las
// sillas de cada mesa. Prefiere una sola zona (el grupo no queda repartido entre
// salones), con el menor número de mesas y la menor cantidad de sillas vacías.
// Devuelve nil si no hay lugar.
func SuggestTables(tables []TableInfo, guests int) []int16 {
	if guests <= 0 {
		return nil
	}
	byZone := map[string][]TableInfo{}
	var zones []string
	var all []TableInfo
	for _, t := range tables {
		if !t.Free {
			continue
		}
		if _, ok := byZone[t.Zona]; !ok {
			zones = append(zones, t.Zona)
		}
		byZone[t.Zona] = append(byZone[t.Zona], t)
		all = append(all, t)
	}
	var best *pick
	for _, z := range zones {
		if p := bestCombo(slices.Clone(byZone[z]), guests); p != nil && p.better(best) {
			best = p
		}
	}
	if best != nil {
		return best.ids
	}
	// Ninguna zona alcanza sola: se combinan mesas de varias zonas.
	if p := bestCombo(all, guests); p != nil {
		return p.ids
	}
	return nil
}

// validPick confirma que las mesas elegidas existen, están libres, alcanzan para
// el grupo y ninguna sobra (quitar cualquiera dejaría a alguien sin silla).
func validPick(floor []TableInfo, ids []int16, guests int) bool {
	if len(ids) == 0 || len(ids) > maxTablesPerGroup {
		return false
	}
	byID := map[int16]TableInfo{}
	for _, t := range floor {
		byID[t.ID] = t
	}
	seats, smallest := 0, 1<<30
	for _, id := range ids {
		t, ok := byID[id]
		if !ok || !t.Free {
			return false
		}
		seats += seatsOf(t)
		smallest = min(smallest, seatsOf(t))
	}
	return seats >= guests && seats-smallest < guests
}
