package notifications

import (
	"context"
	"time"
)

const (
	KindOwnerAlert         = "owner_alert"
	KindClientReminder     = "client_reminder"
	KindClientConfirmation = "client_confirmation"
	KindClientChange       = "client_change"
	KindOwnerChange        = "owner_change"
	// KindClientPending recuerda al cliente que su apartado sigue sin pagar.
	KindClientPending = "client_pending"
)

// Sender define el puerto mínimo para enviar mensajes de texto por WhatsApp.
type Sender interface {
	SendText(ctx context.Context, to, body string) (externalID string, err error)
}

// BotStatus describe la cuenta de WhatsApp vinculada al puente.
type BotStatus struct {
	State  string `json:"estado"`
	Phone  string `json:"numero"`
	Name   string `json:"nombre"`
	QR     string `json:"qr,omitempty"`
	Online bool   `json:"enLinea"`
}

// Linker administra qué número de WhatsApp usa el bot.
type Linker interface {
	Status(ctx context.Context) (BotStatus, error)
	Pair(ctx context.Context, phone string) (code string, err error)
	Logout(ctx context.Context) error
}

// ReservationContext contiene los datos necesarios para redactar avisos y recordatorios.
type ReservationContext struct {
	Folio          string
	StartsAt       time.Time
	GuestName      string
	GuestPhone     string
	Guests         int
	TableIDs       []int16
	Zone           string
	UnitPriceMXN   int
	Occasion       string
	Notes          string
	ContactAddress string
	ContactPhones  string
	PaidWith       string
	// ExpiresAt solo se llena en los apartados sin pagar.
	ExpiresAt time.Time
}

// ChangeContext es un cambio de horario o mesa hecho desde el panel: lo que
// había antes y la reserva tal como quedó.
type ChangeContext struct {
	ID           int64
	Actor        string
	NotifyClient bool
	PrevStart    time.Time
	PrevTables   []int16
	PrevZone     string
	Now          ReservationContext
}

// NotificationRecord representa un registro en whatsapp_notifications.
type NotificationRecord struct {
	ID           int64      `json:"id"`
	Folio        string     `json:"folio"`
	GuestName    string     `json:"nombre"`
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

// Settings es la configuración de WhatsApp que edita el dueño.
type Settings struct {
	Recipients []string `json:"destinatarios"`
	BotPhone   string   `json:"numeroBot"`
	Demo       bool     `json:"pagoDemo"`
}

// Store define el puerto de persistencia para la cola de notificaciones.
type Store interface {
	ListPendingConfirmations(ctx context.Context, limit int) ([]ReservationContext, error)
	MarkConfirmationProcessed(ctx context.Context, folio string) error
	ListPendingClientReminders(ctx context.Context, now time.Time, limit int) ([]ReservationContext, error)
	Recipients(ctx context.Context) ([]string, error)
	// Claim reserva un envío único por folio, tipo y destinatario. claimed es
	// false si ese aviso ya existía, así nunca se manda dos veces.
	// changeID distingue los avisos de cada cambio de una misma reserva (0 en los demás).
	Claim(ctx context.Context, folio, kind, recipient, body string, changeID int64) (id int64, claimed bool, err error)
	ListPendingChanges(ctx context.Context, limit int) ([]ChangeContext, error)
	// ListUnpaidHolds devuelve apartados con WhatsApp que llevan unos minutos sin pagar.
	ListUnpaidHolds(ctx context.Context, now time.Time, limit int) ([]ReservationContext, error)
	MarkChangeProcessed(ctx context.Context, id int64) error
	Finish(ctx context.Context, id int64, status, externalID, errMsg string) error
	ListRecent(ctx context.Context, limit int) ([]NotificationRecord, error)
	GetByID(ctx context.Context, id int64) (NotificationRecord, error)
}

// SettingsStore lee y guarda la configuración de WhatsApp.
type SettingsStore interface {
	ReadSettings(ctx context.Context) (Settings, error)
	SaveSettings(ctx context.Context, actor string, s Settings) error
}
