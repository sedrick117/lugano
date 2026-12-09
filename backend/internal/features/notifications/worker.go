package notifications

import (
	"context"
	"log"
	"strings"
	"time"
)

// Worker envía por WhatsApp: el aviso a dueño y recepción y la confirmación al
// cliente cuando una reserva se paga, y el recordatorio dos horas antes.
type Worker struct {
	Store  Store
	Sender Sender
	Zone   *time.Location
	Now    func() time.Time
	// OwnerPhone es el respaldo de .env si el panel no tiene destinatarios.
	OwnerPhone string
	PublicURL  string
	Kick       chan struct{}
}

// Wake pide un ciclo inmediato sin bloquear (por ejemplo, tras un pago).
func (w Worker) Wake() {
	if w.Kick == nil {
		return
	}
	select {
	case w.Kick <- struct{}{}:
	default:
	}
}

// Run procesa cada 30 segundos o en cuanto alguien llama a Wake.
func (w Worker) Run(ctx context.Context) {
	w.ProcessOnce(ctx)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-w.Kick:
		}
		w.ProcessOnce(ctx)
	}
}

func (w Worker) now() time.Time {
	if w.Now != nil {
		return w.Now()
	}
	return time.Now()
}

// deliver manda un aviso una sola vez por folio, tipo y destinatario.
func (w Worker) deliver(ctx context.Context, folio, kind, to, body string) {
	w.deliverChange(ctx, folio, kind, to, body, 0)
}

// deliverChange es deliver para el aviso de un cambio concreto.
func (w Worker) deliverChange(ctx context.Context, folio, kind, to, body string, changeID int64) {
	id, claimed, err := w.Store.Claim(ctx, folio, kind, to, body, changeID)
	if err != nil {
		log.Printf("[whatsapp] no se pudo registrar %s de %s: %v", kind, folio, err)
		return
	}
	if !claimed {
		return
	}
	if to == "" {
		_ = w.Store.Finish(ctx, id, "failed", "", "Falta configurar el número de destino en Administración › WhatsApp")
		return
	}
	extID, sendErr := w.Sender.SendText(ctx, to, body)
	if sendErr != nil {
		log.Printf("[whatsapp] fallo %s folio %s: %v", kind, folio, sendErr)
		_ = w.Store.Finish(ctx, id, "failed", "", sendErr.Error())
		return
	}
	_ = w.Store.Finish(ctx, id, "sent", extID, "")
}

func (w Worker) recipients(ctx context.Context) []string {
	list, err := w.Store.Recipients(ctx)
	if err != nil {
		log.Printf("[whatsapp] error leyendo destinatarios: %v", err)
	}
	out := []string{}
	for _, p := range list {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 && strings.TrimSpace(w.OwnerPhone) != "" {
		out = append(out, strings.TrimSpace(w.OwnerPhone))
	}
	return out
}

// ProcessOnce procesa un lote de confirmaciones y recordatorios.
func (w Worker) ProcessOnce(ctx context.Context) {
	confirmed, err := w.Store.ListPendingConfirmations(ctx, 20)
	if err != nil {
		log.Printf("[whatsapp] error consultando confirmaciones: %v", err)
	}
	if len(confirmed) > 0 {
		owners := w.recipients(ctx)
		if len(owners) == 0 {
			owners = []string{""}
		}
		for _, item := range confirmed {
			body := w.FormatOwnerAlert(item)
			for _, to := range owners {
				w.deliver(ctx, item.Folio, KindOwnerAlert, to, body)
			}
			if item.GuestPhone != "" {
				w.deliver(ctx, item.Folio, KindClientConfirmation, item.GuestPhone, w.FormatClientConfirmation(item))
			}
			if err := w.Store.MarkConfirmationProcessed(ctx, item.Folio); err != nil {
				log.Printf("[whatsapp] no se pudo cerrar la confirmación %s: %v", item.Folio, err)
			}
		}
	}

	changes, err := w.Store.ListPendingChanges(ctx, 20)
	if err != nil {
		log.Printf("[whatsapp] error consultando cambios: %v", err)
	}
	if len(changes) > 0 {
		owners := w.recipients(ctx)
		if len(owners) == 0 {
			owners = []string{""}
		}
		for _, ch := range changes {
			body := w.FormatOwnerChange(ch)
			for _, to := range owners {
				w.deliverChange(ctx, ch.Now.Folio, KindOwnerChange, to, body, ch.ID)
			}
			if ch.NotifyClient && ch.Now.GuestPhone != "" {
				w.deliverChange(ctx, ch.Now.Folio, KindClientChange, ch.Now.GuestPhone, w.FormatClientChange(ch), ch.ID)
			}
			if err := w.Store.MarkChangeProcessed(ctx, ch.ID); err != nil {
				log.Printf("[whatsapp] no se pudo cerrar el cambio %d: %v", ch.ID, err)
			}
		}
	}

	holds, err := w.Store.ListUnpaidHolds(ctx, w.now(), 20)
	if err != nil {
		log.Printf("[whatsapp] error consultando apartados sin pagar: %v", err)
	}
	for _, item := range holds {
		w.deliver(ctx, item.Folio, KindClientPending, item.GuestPhone, w.FormatClientPending(item))
	}

	reminders, err := w.Store.ListPendingClientReminders(ctx, w.now(), 20)
	if err != nil {
		log.Printf("[whatsapp] error consultando recordatorios 2h: %v", err)
		return
	}
	for _, item := range reminders {
		w.deliver(ctx, item.Folio, KindClientReminder, item.GuestPhone, w.FormatClientReminder(item))
	}
}
