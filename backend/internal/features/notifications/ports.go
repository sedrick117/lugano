package notifications

import (
	"context"
	"time"
)

const (
	KindOwnerAlert     = "owner_alert"
	KindClientReminder = "client_reminder"
)

// Sender define el puerto mínimo para enviar mensajes de texto por WhatsApp.
type Sender interface {
	SendText(ctx context.Context, to, body string) (externalID string, err error)
}

// ReservationContext contiene los datos necesarios para redactar avisos y recordatorios.
type ReservationContext struct {
	Folio          string
	StartsAt       time.Time
	GuestName      string
	GuestPhone     string
	Guests         int
	TableIDs       []int16
	UnitPriceMXN   int
	Occasion       string
	ContactAddress string
	OwnerPhone     string
}

// NotificationRecord representa un registro en whatsapp_notifications.
type NotificationRecord struct {
	ID           int64      `json:"id"`
	Folio        string     `json:"folio"`
	Kind         string     `json:"kind"`
	Recipient    string     `json:"recipient"`
	MessageBody  string     `json:"messageBody"`
	Status       string     `json:"status"`
	ExternalID   string     `json:"externalId"`
	ErrorMessage string     `json:"errorMessage"`
	Attempts     int        `json:"attempts"`
	SentAt       *time.Time `json:"sentAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
}

// Store define el puerto de persistencia para la cola de notificaciones.
type Store interface {
	ListPendingOwnerAlerts(ctx context.Context, limit int) ([]ReservationContext, error)
	ListPendingClientReminders(ctx context.Context, now time.Time, limit int) ([]ReservationContext, error)
	RecordResult(ctx context.Context, folio, kind, recipient, body, status, externalID, errMsg string) error
	ListRecent(ctx context.Context, limit int) ([]NotificationRecord, error)
	GetByID(ctx context.Context, id int64) (NotificationRecord, error)
	UpdateRetryResult(ctx context.Context, id int64, status, externalID, errMsg string) error
}
