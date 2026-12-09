package reservations

import (
	"slices"
	"testing"
)

func tbl(id int16, zone string, free bool, seats int) TableInfo {
	return TableInfo{ID: id, Zona: zone, Free: free, Seats: seats, Shape: "cuadrada"}
}

func TestSuggestTablesKeepsGroupInOneZone(t *testing.T) {
	tables := []TableInfo{
		tbl(1, "Terraza", true, 4), tbl(2, "Terraza", false, 4), tbl(3, "Terraza", true, 2),
		tbl(4, "Salón", true, 4), tbl(5, "Salón", true, 4), tbl(6, "Salón", true, 4),
	}
	if got := SuggestTables(tables, 8); !slices.Equal(got, []int16{4, 5}) {
		t.Fatalf("esperaba mesas contiguas del salón [4 5], obtuve %v", got)
	}
}

func TestSuggestTablesFitsSeats(t *testing.T) {
	tables := []TableInfo{
		tbl(1, "Salón", true, 4), tbl(7, "Terraza", true, 2), tbl(11, "Privado", true, 8),
	}
	if got := SuggestTables(tables, 2); !slices.Equal(got, []int16{7}) {
		t.Fatalf("una pareja debe ir a la mesa de 2, obtuve %v", got)
	}
	if got := SuggestTables(tables, 7); !slices.Equal(got, []int16{11}) {
		t.Fatalf("7 personas caben en la mesa larga de 8, obtuve %v", got)
	}
}

func TestSuggestTablesAcrossZonesWhenNeeded(t *testing.T) {
	tables := []TableInfo{tbl(1, "A", true, 4), tbl(2, "B", true, 4), tbl(9, "C", true, 4)}
	if got := SuggestTables(tables, 8); !slices.Equal(got, []int16{1, 2}) {
		t.Fatalf("esperaba [1 2], obtuve %v", got)
	}
	if got := SuggestTables(tables, 13); got != nil {
		t.Fatalf("sin cupo debe devolver nil, obtuve %v", got)
	}
}

func TestValidPickRejectsExtraTables(t *testing.T) {
	floor := []TableInfo{tbl(1, "A", true, 4), tbl(2, "A", true, 4), tbl(3, "A", false, 4)}
	if !validPick(floor, []int16{1, 2}, 6) {
		t.Fatal("dos mesas de 4 alcanzan para 6")
	}
	if validPick(floor, []int16{1, 2}, 4) {
		t.Fatal("una mesa sobra para 4 personas")
	}
	if validPick(floor, []int16{3}, 2) {
		t.Fatal("una mesa ocupada no se puede elegir")
	}
}
