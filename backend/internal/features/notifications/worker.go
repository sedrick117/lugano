package notifications

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

// Worker procesa periódicamente avisos al dueño y recordatorios 2 horas antes al cliente.
type Worker struct {
	Store      Store
	Sender     Sender
	Zone       *time.Location
	Now        func() time.Time
	OwnerPhone string
	PublicURL  string
}

// Run ejecuta el ciclo de notificaciones cada 30 segundos hasta que el contexto se cancele.
func (w Worker) Run(ctx context.Context) {
	w.ProcessOnce(ctx)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.ProcessOnce(ctx)
		}
	}
}

// ProcessOnce procesa un lote de avisos al dueño y recordatorios próximos.
func (w Worker) ProcessOnce(ctx context.Context) {
	now := time.Now()
	if w.Now != nil {
		now = w.Now()
	}

	alerts, err := w.Store.ListPendingOwnerAlerts(ctx, 20)
	if err != nil {
		log.Printf("[whatsapp] error consultando owner_alerts: %v", err)
	} else {
		for _, item := range alerts {
			recipient := strings.TrimSpace(w.OwnerPhone)
			if recipient == "" {
				recipient = strings.TrimSpace(item.OwnerPhone)
			}
			body := w.FormatOwnerAlert(item)
			if recipient == "" {
				_ = w.Store.RecordResult(ctx, item.Folio, KindOwnerAlert, "", body, "failed", "", "Falta configurar el teléfono WhatsApp del dueño")
				continue
			}
			extID, sendErr := w.Sender.SendText(ctx, recipient, body)
			if sendErr != nil {
				log.Printf("[whatsapp] fallo aviso dueño folio %s: %v", item.Folio, sendErr)
				_ = w.Store.RecordResult(ctx, item.Folio, KindOwnerAlert, recipient, body, "failed", "", sendErr.Error())
				continue
			}
			_ = w.Store.RecordResult(ctx, item.Folio, KindOwnerAlert, recipient, body, "sent", extID, "")
		}
	}

	reminders, err := w.Store.ListPendingClientReminders(ctx, now, 20)
	if err != nil {
		log.Printf("[whatsapp] error consultando recordatorios 2h: %v", err)
	} else {
		for _, item := range reminders {
			body := w.FormatClientReminder(item)
			extID, sendErr := w.Sender.SendText(ctx, item.GuestPhone, body)
			if sendErr != nil {
				log.Printf("[whatsapp] fallo recordatorio cliente folio %s: %v", item.Folio, sendErr)
				_ = w.Store.RecordResult(ctx, item.Folio, KindClientReminder, item.GuestPhone, body, "failed", "", sendErr.Error())
				continue
			}
			_ = w.Store.RecordResult(ctx, item.Folio, KindClientReminder, item.GuestPhone, body, "sent", extID, "")
		}
	}
}

// FormatOwnerAlert construye el mensaje para el dueño con todos los detalles de la reservación.
func (w Worker) FormatOwnerAlert(item ReservationContext) string {
	localTime := item.StartsAt
	if w.Zone != nil {
		localTime = localTime.In(w.Zone)
	}
	fecha := localTime.Format("02/01/2006")
	hora := localTime.Format("15:04")
	mesas := formatTables(item.TableIDs)
	importe := len(item.TableIDs) * item.UnitPriceMXN
	telefono := item.GuestPhone
	if telefono == "" {
		telefono = "Sin teléfono"
	}
	ocasion := item.Occasion
	if ocasion == "" {
		ocasion = "Estándar"
	}
	baseURL := strings.TrimRight(w.PublicURL, "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8786"
	}

	return fmt.Sprintf(
		"🍽️ *Nueva reservación confirmada en Lugano*\n\n"+
			"🧾 *Folio:* %s\n"+
			"👤 *Cliente:* %s\n"+
			"📱 *Teléfono:* %s\n"+
			"📅 *Fecha:* %s\n"+
			"🕒 *Hora:* %s hrs\n"+
			"👥 *Invitados:* %d\n"+
			"🪑 *Mesa(s):* %s\n"+
			"🎉 *Ocasión:* %s\n"+
			"💳 *Importe:* $%d MXN\n\n"+
			"🔗 *Detalle:* %s/comprobante?folio=%s",
		item.Folio, item.GuestName, telefono, fecha, hora, item.Guests, mesas, ocasion, importe, baseURL, item.Folio,
	)
}

// FormatClientReminder construye el recordatorio 2 horas antes para el cliente.
func (w Worker) FormatClientReminder(item ReservationContext) string {
	localTime := item.StartsAt
	if w.Zone != nil {
		localTime = localTime.In(w.Zone)
	}
	hora := localTime.Format("15:04")
	fecha := localTime.Format("02/01/2006")
	mesas := formatTables(item.TableIDs)
	lugar := strings.TrimSpace(item.ContactAddress)
	if lugar == "" {
		lugar = "Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque"
	}

	return fmt.Sprintf(
		"✨ *¡Hola %s!* Te recordamos tu reservación en *Lugano* dentro de aproximadamente 2 horas:\n\n"+
			"📅 *Fecha:* %s\n"+
			"🕒 *Hora:* %s hrs\n"+
			"🪑 *Mesa(s):* %s\n"+
			"👥 *Invitados:* %d\n"+
			"📍 *Lugar:* Lugano — %s\n"+
			"🧾 *Folio:* %s\n\n"+
			"🥂 ¡Te esperamos!",
		item.GuestName, fecha, hora, mesas, item.Guests, lugar, item.Folio,
	)
}

func formatTables(ids []int16) string {
	if len(ids) == 0 {
		return "Por asignar"
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprintf("Mesa %d", id)
	}
	return strings.Join(parts, ", ")
}
