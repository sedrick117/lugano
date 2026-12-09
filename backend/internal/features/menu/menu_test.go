package menu

import "testing"

func TestValidateMenu(t *testing.T) {
	price := 245
	items, err := Validate([]Item{
		{Category: " Pastas ", Name: " Carbonara ", Price: &price, Active: true},
		{},
	})
	if err != nil || len(items) != 1 || items[0].Category != "Pastas" || items[0].Name != "Carbonara" {
		t.Fatal(items, err)
	}
	zero := 0
	if _, err := Validate([]Item{{Category: "Pastas", Name: "X", Price: &zero}}); err != ErrInvalid {
		t.Fatal("precio cero debe rechazarse")
	}
	if _, err := Validate([]Item{{Category: "", Name: "Sin categoría"}}); err != ErrInvalid {
		t.Fatal("categoría vacía debe rechazarse")
	}
}
