package quotes

import (
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"net/http"
)

func money(n int64) string { return fmt.Sprintf("$%d.%02d", n/100, n%100) }
func document(q Quote) ([]byte, error) {
	m := maroto.New(config.NewBuilder().WithLeftMargin(18).WithRightMargin(18).WithTopMargin(18).WithTitle("Cotización de evento · Lugano", true).Build())
	m.AddRows(text.NewRow(13, "Lugano", props.Text{Family: "Times", Size: 26, Color: &props.Color{Red: 112, Green: 80, Blue: 53}}),
		text.NewRow(10, "Cotización de evento privado", props.Text{Size: 16}),
		text.NewAutoRow(q.Evento, props.Text{Size: 15, Style: fontstyle.Bold, Bottom: 3}),
		text.NewAutoRow("Cliente: "+q.Cliente+"   |   Teléfono: "+q.Telefono, props.Text{Size: 11, Bottom: 2}),
		text.NewAutoRow(q.Inicio.In(zone).Format("02/01/2006 · 15:04")+" h   |   "+fmt.Sprint(q.Personas)+" personas", props.Text{Size: 11, Bottom: 2}),
		text.NewAutoRow("Folio: "+q.ID, props.Text{Size: 9, Bottom: 6}))
	add := func(a, b, c, d string, style fontstyle.Type) {
		left := props.Text{Size: 10, Top: 2, Bottom: 2, Style: style}
		right := left
		right.Align = align.Right
		m.AddRows(row.New().Add(text.NewCol(5, a, left), text.NewCol(1, b, right), text.NewCol(3, c, right), text.NewCol(3, d, right)))
	}
	add("Concepto", "Cant.", "Unitario (MXN)", "Importe (MXN)", fontstyle.Bold)
	var total int64
	for _, i := range q.Conceptos {
		sub := int64(i.Cantidad) * i.Centavos
		total += sub
		add(i.Concepto, fmt.Sprint(i.Cantidad), money(i.Centavos), money(sub), fontstyle.Normal)
	}
	m.AddRows(text.NewAutoRow("Total   "+money(total)+" MXN", props.Text{Size: 15, Style: fontstyle.Bold, Align: align.Right, Top: 5}))
	doc, err := m.Generate()
	if err != nil {
		return nil, err
	}
	return doc.GetBytes(), nil
}
func (a API) pdf(w http.ResponseWriter, r *http.Request) {
	rows, e := a.Pool.Query(r.Context(), "SELECT "+fields+" FROM quotes WHERE id=$1", r.PathValue("id"))
	if e != nil {
		http.Error(w, "Error al consultar la cotización", 500)
		return
	}
	q, e := pgx.CollectOneRow(rows, scan)
	if errors.Is(e, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if e != nil {
		http.Error(w, "Error al leer la cotización", 500)
		return
	}
	if q.Estado == "solicitada" {
		http.Error(w, "Guarda los conceptos primero", 409)
		return
	}
	content, e := document(q)
	if e != nil {
		http.Error(w, "Error al generar el PDF", 500)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=Lugano-"+q.ID+".pdf")
	w.Write(content)
}
