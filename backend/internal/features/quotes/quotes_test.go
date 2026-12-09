package quotes

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInvalidRequest(t *testing.T) {
	for _, body := range []string{"{}", "not-json", `{"Cliente":"Ana","Evento":"Cena","Telefono":"6180000000","Fecha":"2000-01-01","Hora":"19:00","Personas":4}`} {
		w := httptest.NewRecorder()
		API{}.create(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatalf("invalid request returned %d", w.Code)
		}
	}
}
func TestInvalidItems(t *testing.T) {
	for _, items := range [][]Item{nil, {{Concepto: "Cena", Cantidad: 1, Centavos: -10}}, {{Concepto: "", Cantidad: 2, Centavos: 1000}}} {
		data, _ := json.Marshal(items)
		w := httptest.NewRecorder()
		API{}.price(w, httptest.NewRequest("PUT", "/", bytes.NewReader(data)))
		if w.Code != 400 {
			t.Fatalf("invalid items returned %d", w.Code)
		}
	}
}
func TestQuotePDF(t *testing.T) {
	if money(1299) != "$12.99" {
		t.Fatal("incorrect centavos")
	}
	q := Quote{ID: "prueba", Evento: "Cena privada", Cliente: "Adrián", Inicio: time.Now(), Personas: 4, Conceptos: []Item{{Concepto: "Menú", Cantidad: 4, Centavos: 32550}}}
	data, e := document(q)
	if e != nil || !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatal("PDF generation failed", e)
	}
}
