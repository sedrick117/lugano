package notifications

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ShortFolio es el código corto que aparece en el ticket y en los mensajes.
func ShortFolio(folio string) string {
	if len(folio) < 8 {
		return strings.ToUpper(folio)
	}
	return strings.ToUpper(folio[:8])
}

func (w Worker) local(t time.Time) time.Time {
	if w.Zone != nil {
		return t.In(w.Zone)
	}
	return t
}

var weekdays = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
var months = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

func longDate(t time.Time) string {
	return fmt.Sprintf("%s %d de %s", weekdays[t.Weekday()], t.Day(), months[t.Month()-1])
}

func clock(t time.Time) string {
	h := t.Hour() % 12
	if h == 0 {
		h = 12
	}
	period := "a. m."
	if t.Hour() >= 12 {
		period = "p. m."
	}
	return fmt.Sprintf("%d:%02d %s", h, t.Minute(), period)
}

func formatTables(ids []int16) string {
	if len(ids) == 0 {
		return "Por asignar"
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprint(id)
	}
	if len(ids) == 1 {
		return "Mesa " + parts[0]
	}
	return "Mesas " + strings.Join(parts, ", ")
}

func (w Worker) baseURL() string {
	if b := strings.TrimRight(w.PublicURL, "/"); b != "" {
		return b
	}
	return "http://127.0.0.1:8786"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

var occasionNames = map[string]string{
	"cumpleanos":     "Cumpleaños",
	"aniversario":    "Aniversario",
	"pedida_de_mano": "Pedida de mano",
	"cena_romantica": "Cena romántica",
	"negocios":       "Reunión de negocios",
	"graduacion":     "Graduación o celebración",
	"otra":           "Otra ocasión",
}

func occasionName(v string) string {
	if v == "" || v == "regular" {
		return ""
	}
	if n, ok := occasionNames[v]; ok {
		return n
	}
	return strings.ReplaceAll(v, "_", " ")
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

func firstName(name string) string {
	if f := strings.Fields(name); len(f) > 0 {
		return capitalize(strings.ToLower(f[0]))
	}
	return name
}

// tablesText devuelve "Mesa 3" o "Mesas 1 y 2", con la zona si se conoce.
func tablesText(ids []int16, zone string) string {
	var out string
	switch len(ids) {
	case 0:
		out = "Mesa por asignar"
	case 1:
		out = fmt.Sprintf("Mesa %d", ids[0])
	default:
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = fmt.Sprint(id)
		}
		out = "Mesas " + strings.Join(parts[:len(parts)-1], ", ") + " y " + parts[len(parts)-1]
	}
	if zone != "" {
		out += " · " + zone
	}
	return out
}

// prettyPhone deja +52 618 123 4567 para que se lea y se pueda tocar.
func prettyPhone(p string) string {
	d := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, p)
	if strings.HasPrefix(d, "521") && len(d) == 13 {
		d = "52" + d[3:]
	}
	if strings.HasPrefix(d, "52") && len(d) == 12 {
		return fmt.Sprintf("+52 %s %s %s", d[2:5], d[5:8], d[8:])
	}
	return p
}

func digits(p string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, p)
}

func firstPhone(list string) string {
	for _, part := range strings.FieldsFunc(list, func(r rune) bool { return r == '·' || r == ',' || r == '/' }) {
		if p := strings.TrimSpace(part); p != "" {
			return p
		}
	}
	return ""
}

func (w Worker) address(item ReservationContext) string {
	if a := strings.TrimSpace(item.ContactAddress); a != "" {
		return a
	}
	return "Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque"
}

func mapsLink(address string) string {
	return "https://maps.google.com/?q=" + url.QueryEscape("Restaurante Lugano "+address+" Durango")
}

const rule = "───────────────"

// FormatOwnerAlert es el aviso a dueño y recepción de una reservación pagada.
func (w Worker) FormatOwnerAlert(item ReservationContext) string {
	t := w.local(item.StartsAt)
	var b strings.Builder
	b.WriteString("🔔 *Nueva reservación pagada*\n")
	b.WriteString(rule + "\n\n")
	fmt.Fprintf(&b, "👤 *%s*\n", item.GuestName)
	fmt.Fprintf(&b, "👥 %s\n", plural(item.Guests, "persona", "personas"))
	fmt.Fprintf(&b, "📅 %s\n", capitalize(longDate(t)))
	fmt.Fprintf(&b, "🕘 *%s*\n", clock(t))
	fmt.Fprintf(&b, "🍽️ %s\n", tablesText(item.TableIDs, item.Zone))
	paid := "pagado con tarjeta"
	switch item.PaidWith {
	case "demo":
		paid = "pago de demostración"
	case "manual", "efectivo":
		paid = "cobro en recepción"
	}
	fmt.Fprintf(&b, "💳 $%d MXN · %s\n", len(item.TableIDs)*item.UnitPriceMXN, paid)
	if o := occasionName(item.Occasion); o != "" {
		fmt.Fprintf(&b, "🎉 %s\n", o)
	}
	if n := strings.TrimSpace(item.Notes); n != "" {
		fmt.Fprintf(&b, "📝 _%s_\n", n)
	}
	if item.GuestPhone != "" {
		fmt.Fprintf(&b, "\n📱 %s\nEscribirle: https://wa.me/%s\n", prettyPhone(item.GuestPhone), digits(item.GuestPhone))
	}
	b.WriteString("\n" + rule + "\n")
	fmt.Fprintf(&b, "Folio ```%s```\nTicket: %s/ticket/%s", ShortFolio(item.Folio), w.baseURL(), item.Folio)
	return b.String()
}

// FormatClientConfirmation llega al cliente en cuanto su pago se aprueba.
func (w Worker) FormatClientConfirmation(item ReservationContext) string {
	t := w.local(item.StartsAt)
	var b strings.Builder
	b.WriteString("*LUGANO* · Desde 1994\n")
	b.WriteString(rule + "\n\n")
	fmt.Fprintf(&b, "Hola %s, tu mesa está *confirmada* ✅\n\n", firstName(item.GuestName))
	fmt.Fprintf(&b, "📅 *%s*\n", capitalize(longDate(t)))
	fmt.Fprintf(&b, "🕘 *%s*\n", clock(t))
	fmt.Fprintf(&b, "👥 %s\n", plural(item.Guests, "persona", "personas"))
	fmt.Fprintf(&b, "🍽️ %s\n", tablesText(item.TableIDs, item.Zone))
	if o := occasionName(item.Occasion); o != "" {
		fmt.Fprintf(&b, "🎉 %s · lo tendremos presente\n", o)
	}
	b.WriteString("\n🎟️ *Tu ticket de entrada*\n")
	fmt.Fprintf(&b, "%s/ticket/%s\n", w.baseURL(), item.Folio)
	fmt.Fprintf(&b, "Folio ```%s```\n", ShortFolio(item.Folio))
	b.WriteString("_Muestra el código QR en recepción. Sirve para una sola entrada._\n\n")
	addr := w.address(item)
	fmt.Fprintf(&b, "📍 %s\n%s\n", addr, mapsLink(addr))
	if tel := firstPhone(item.ContactPhones); tel != "" {
		fmt.Fprintf(&b, "\n¿Algún cambio? Llámanos al %s.", tel)
	}
	b.WriteString("\nTe enviaremos un recordatorio 2 horas antes.")
	return b.String()
}

// FormatClientReminder construye el recordatorio 2 horas antes para el cliente.
func (w Worker) FormatClientReminder(item ReservationContext) string {
	t := w.local(item.StartsAt)
	var b strings.Builder
	b.WriteString("⏰ *Hoy te esperamos en Lugano*\n")
	b.WriteString(rule + "\n\n")
	fmt.Fprintf(&b, "Hola %s, tu mesa estará lista a las *%s*\n\n", firstName(item.GuestName), clock(t))
	fmt.Fprintf(&b, "👥 %s\n", plural(item.Guests, "persona", "personas"))
	fmt.Fprintf(&b, "🍽️ %s\n", tablesText(item.TableIDs, item.Zone))
	addr := w.address(item)
	fmt.Fprintf(&b, "📍 %s\n%s\n\n", addr, mapsLink(addr))
	fmt.Fprintf(&b, "🎟️ Ten a la mano tu ticket:\n%s/ticket/%s\n", w.baseURL(), item.Folio)
	fmt.Fprintf(&b, "Folio ```%s```", ShortFolio(item.Folio))
	if tel := firstPhone(item.ContactPhones); tel != "" {
		fmt.Fprintf(&b, "\n\n¿Se te hace tarde? Avísanos al %s.", tel)
	}
	return b.String()
}

// changeLines describe qué cambió: solo los renglones distintos llevan "antes".
func (w Worker) changeLines(b *strings.Builder, ch ChangeContext) {
	before, after := w.local(ch.PrevStart), w.local(ch.Now.StartsAt)
	if longDate(before) != longDate(after) {
		fmt.Fprintf(b, "📅 *%s*\n     ~%s~\n", capitalize(longDate(after)), capitalize(longDate(before)))
	} else {
		fmt.Fprintf(b, "📅 %s\n", capitalize(longDate(after)))
	}
	if clock(before) != clock(after) {
		fmt.Fprintf(b, "🕘 *%s*\n     ~%s~\n", clock(after), clock(before))
	} else {
		fmt.Fprintf(b, "🕘 %s\n", clock(after))
	}
	prev, next := tablesText(ch.PrevTables, ch.PrevZone), tablesText(ch.Now.TableIDs, ch.Now.Zone)
	if prev != next {
		fmt.Fprintf(b, "🍽️ *%s*\n     ~%s~\n", next, prev)
	} else {
		fmt.Fprintf(b, "🍽️ %s\n", next)
	}
	fmt.Fprintf(b, "👥 %s\n", plural(ch.Now.Guests, "persona", "personas"))
}

// FormatClientChange avisa al cliente que el restaurante movió su reservación.
func (w Worker) FormatClientChange(ch ChangeContext) string {
	item := ch.Now
	var b strings.Builder
	b.WriteString("*LUGANO* · Desde 1994\n")
	b.WriteString(rule + "\n\n")
	fmt.Fprintf(&b, "Hola %s, hicimos un *cambio en tu reservación* ✏️\n\n", firstName(item.GuestName))
	w.changeLines(&b, ch)
	b.WriteString("\n🎟️ *Tu ticket sigue siendo el mismo*\n")
	fmt.Fprintf(&b, "%s/ticket/%s\n", w.baseURL(), item.Folio)
	fmt.Fprintf(&b, "Folio ```%s```\n", ShortFolio(item.Folio))
	if tel := firstPhone(item.ContactPhones); tel != "" {
		fmt.Fprintf(&b, "\n¿No te queda bien? Llámanos al %s y lo ajustamos.", tel)
	}
	return b.String()
}

// FormatOwnerChange avisa al restaurante de un cambio hecho desde el panel.
func (w Worker) FormatOwnerChange(ch ChangeContext) string {
	item := ch.Now
	var b strings.Builder
	b.WriteString("✏️ *Reservación modificada*\n")
	b.WriteString(rule + "\n\n")
	fmt.Fprintf(&b, "👤 *%s*\n", item.GuestName)
	w.changeLines(&b, ch)
	who := ch.Actor
	if who != "" {
		who = "@" + who
	}
	switch {
	case !ch.NotifyClient:
		fmt.Fprintf(&b, "\nCambio de %s · *no* se avisó al cliente\n", who)
	case item.GuestPhone == "":
		fmt.Fprintf(&b, "\nCambio de %s · el cliente no dejó WhatsApp\n", who)
	default:
		fmt.Fprintf(&b, "\nCambio de %s · se avisó al cliente\n", who)
	}
	b.WriteString(rule + "\n")
	fmt.Fprintf(&b, "Folio ```%s```", ShortFolio(item.Folio))
	return b.String()
}

// FormatClientPending le recuerda al cliente que su mesa sigue apartada y
// cómo terminar el pago antes de que se libere.
func (w Worker) FormatClientPending(item ReservationContext) string {
	t := w.local(item.StartsAt)
	var b strings.Builder
	b.WriteString("*LUGANO* · Desde 1994\n")
	b.WriteString(rule + "\n\n")
	fmt.Fprintf(&b, "Hola %s, tu mesa está *apartada* ⏳\n\n", firstName(item.GuestName))
	fmt.Fprintf(&b, "📅 *%s*\n", capitalize(longDate(t)))
	fmt.Fprintf(&b, "🕘 *%s*\n", clock(t))
	fmt.Fprintf(&b, "👥 %s\n", plural(item.Guests, "persona", "personas"))
	fmt.Fprintf(&b, "🍽️ %s\n\n", tablesText(item.TableIDs, item.Zone))
	fmt.Fprintf(&b, "Para confirmarla, completa el pago de *$%d MXN* antes de las *%s*:\n", len(item.TableIDs)*item.UnitPriceMXN, clock(w.local(item.ExpiresAt)))
	fmt.Fprintf(&b, "%s/pago/%s\n\n", w.baseURL(), item.Folio)
	b.WriteString("_Al pagar te llega aquí tu ticket con QR. Si no se completa, la mesa se libera sola._")
	return b.String()
}
