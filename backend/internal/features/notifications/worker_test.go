package notifications

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeSender struct {
	sent []struct{ to, body string }
	err  error
}

func (f *fakeSender) SendText(_ context.Context, to, body string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.sent = append(f.sent, struct{ to, body string }{to, body})
	return "wa-msg-123", nil
}

type claim struct {
	folio, kind, to, status, errMsg string
	change                          int64
}

type fakeStore struct {
	confirmations []ReservationContext
	reminders     []ReservationContext
	recipients    []string
	claims        []claim
	processed     []string
	changes       []ChangeContext
	changesDone   []int64
	holds         []ReservationContext
}

func (f *fakeStore) ListPendingConfirmations(context.Context, int) ([]ReservationContext, error) {
	return f.confirmations, nil
}
func (f *fakeStore) MarkConfirmationProcessed(_ context.Context, folio string) error {
	f.processed = append(f.processed, folio)
	return nil
}
func (f *fakeStore) ListPendingClientReminders(context.Context, time.Time, int) ([]ReservationContext, error) {
	return f.reminders, nil
}
func (f *fakeStore) Recipients(context.Context) ([]string, error) { return f.recipients, nil }
func (f *fakeStore) ListPendingChanges(context.Context, int) ([]ChangeContext, error) {
	return f.changes, nil
}
func (f *fakeStore) ListUnpaidHolds(context.Context, time.Time, int) ([]ReservationContext, error) {
	return f.holds, nil
}
func (f *fakeStore) MarkChangeProcessed(_ context.Context, id int64) error {
	f.changesDone = append(f.changesDone, id)
	return nil
}
func (f *fakeStore) Claim(_ context.Context, folio, kind, to, _ string, change int64) (int64, bool, error) {
	for _, c := range f.claims {
		if c.folio == folio && c.kind == kind && c.to == to && c.change == change {
			return 0, false, nil
		}
	}
	f.claims = append(f.claims, claim{folio: folio, kind: kind, to: to, change: change, status: "pending"})
	return int64(len(f.claims)), true, nil
}
func (f *fakeStore) Finish(_ context.Context, id int64, status, _, errMsg string) error {
	f.claims[id-1].status, f.claims[id-1].errMsg = status, errMsg
	return nil
}
func (f *fakeStore) ListRecent(context.Context, int) ([]NotificationRecord, error) { return nil, nil }
func (f *fakeStore) GetByID(context.Context, int64) (NotificationRecord, error) {
	return NotificationRecord{}, nil
}

func zone(t *testing.T) *time.Location {
	z, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	return z
}

func TestConfirmationGoesToEveryOwnerAndToClient(t *testing.T) {
	z := zone(t)
	starts := time.Date(2026, 12, 10, 20, 0, 0, 0, z)
	store := &fakeStore{
		recipients: []string{"+526189990000", "+526181112222"},
		confirmations: []ReservationContext{{
			Folio: "0b4c2a5e-1d2f-4a6b-9c8d-7e6f5a4b3c2d", StartsAt: starts, GuestName: "Ana Pérez",
			GuestPhone: "+526181112233", Guests: 6, TableIDs: []int16{2, 3}, Zone: "Salón principal",
			UnitPriceMXN: 100, PaidWith: "demo",
		}},
	}
	sender := &fakeSender{}
	w := Worker{Store: store, Sender: sender, Zone: z, Now: func() time.Time { return starts.Add(-24 * time.Hour) }, PublicURL: "https://lugano.test"}
	w.ProcessOnce(context.Background())

	if len(sender.sent) != 3 {
		t.Fatalf("esperaba 2 avisos al dueño y 1 confirmación, hubo %d", len(sender.sent))
	}
	owner := sender.sent[0].body
	for _, want := range []string{"Ana Pérez", "8:00 p. m.", "Mesas 2 y 3", "$200 MXN", "demostración", "0B4C2A5E", "https://lugano.test/ticket/"} {
		if !strings.Contains(owner, want) {
			t.Errorf("el aviso al dueño no contiene %q:\n%s", want, owner)
		}
	}
	if sender.sent[2].to != "+526181112233" || !strings.Contains(sender.sent[2].body, "/ticket/0b4c2a5e") {
		t.Fatalf("confirmación al cliente inesperada: %+v", sender.sent[2])
	}
	if len(store.processed) != 1 {
		t.Fatal("la confirmación debe marcarse como procesada")
	}

	// Un segundo ciclo con el mismo folio no repite ningún mensaje.
	w.ProcessOnce(context.Background())
	if len(sender.sent) != 3 {
		t.Fatalf("se repitieron mensajes: %d", len(sender.sent))
	}
}

func TestConfirmationWithoutRecipientsLeavesActionableFailure(t *testing.T) {
	store := &fakeStore{confirmations: []ReservationContext{{Folio: "f1", StartsAt: time.Now(), GuestName: "Luis", TableIDs: []int16{1}}}}
	w := Worker{Store: store, Sender: &fakeSender{}}
	w.ProcessOnce(context.Background())
	if len(store.claims) != 1 || store.claims[0].status != "failed" || !strings.Contains(store.claims[0].errMsg, "WhatsApp") {
		t.Fatalf("esperaba un pendiente fallido sin destinatario: %+v", store.claims)
	}
}

func TestReminderFailureIsRecorded(t *testing.T) {
	store := &fakeStore{reminders: []ReservationContext{{Folio: "f2", StartsAt: time.Now().Add(time.Hour), GuestName: "Carlos", GuestPhone: "+526180001122", Guests: 2, TableIDs: []int16{5}}}}
	w := Worker{Store: store, Sender: &fakeSender{err: errors.New("puente caído")}}
	w.ProcessOnce(context.Background())
	if len(store.claims) != 1 || store.claims[0].status != "failed" || store.claims[0].errMsg != "puente caído" {
		t.Fatalf("resultado inesperado: %+v", store.claims)
	}
}

func TestNormalizePhone(t *testing.T) {
	for in, want := range map[string]string{"618 123 4567": "+526181234567", "+52 1 618 123 4567": "+526181234567", "+1 555 123 4567": "+15551234567"} {
		if got, err := NormalizePhone(in); err != nil || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := NormalizePhone("123"); err == nil {
		t.Error("un número corto debe rechazarse")
	}
}

func TestChangeNotifiesClientAndOwnerOncePerChange(t *testing.T) {
	z := zone(t)
	before := time.Date(2026, 12, 18, 19, 0, 0, 0, z)
	after := time.Date(2026, 12, 19, 21, 0, 0, 0, z)
	now := ReservationContext{
		Folio: "0b4c2a5e-1d2f-4a6b-9c8d-7e6f5a4b3c2d", StartsAt: after, GuestName: "ana pérez",
		GuestPhone: "+526181112233", Guests: 4, TableIDs: []int16{8}, Zone: "Terraza", ContactPhones: "618 130 1040",
	}
	store := &fakeStore{
		recipients: []string{"+526189990000"},
		changes: []ChangeContext{
			{ID: 7, Actor: "recepcion", NotifyClient: true, PrevStart: before, PrevTables: []int16{2}, PrevZone: "Salón principal", Now: now},
			{ID: 8, Actor: "recepcion", NotifyClient: false, PrevStart: after, PrevTables: []int16{7}, PrevZone: "Terraza", Now: now},
		},
	}
	sender := &fakeSender{}
	w := Worker{Store: store, Sender: sender, Zone: z, Now: func() time.Time { return before.Add(-48 * time.Hour) }, PublicURL: "https://lugano.test"}
	w.ProcessOnce(context.Background())

	// Cambio 7: dueño y cliente. Cambio 8: solo dueño.
	if len(sender.sent) != 3 {
		t.Fatalf("esperaba 3 mensajes, hubo %d", len(sender.sent))
	}
	client := sender.sent[1]
	if client.to != "+526181112233" {
		t.Fatalf("el segundo mensaje debía ir al cliente: %+v", client)
	}
	for _, want := range []string{"Hola Ana", "cambio en tu reservación", "*Sábado 19 de diciembre*", "~Viernes 18 de diciembre~", "*9:00 p. m.*", "~7:00 p. m.~", "*Mesa 8 · Terraza*", "~Mesa 2 · Salón principal~", "/ticket/0b4c2a5e", "618 130 1040"} {
		if !strings.Contains(client.body, want) {
			t.Errorf("el aviso al cliente no contiene %q:\n%s", want, client.body)
		}
	}
	if !strings.Contains(sender.sent[0].body, "se avisó al cliente") || !strings.Contains(sender.sent[2].body, "*no* se avisó") {
		t.Errorf("el aviso al dueño debe decir si se avisó al cliente:\n%s\n---\n%s", sender.sent[0].body, sender.sent[2].body)
	}
	if strings.Contains(sender.sent[2].body, "~9:00 p. m.~") {
		t.Errorf("lo que no cambió no debe salir tachado:\n%s", sender.sent[2].body)
	}
	if len(store.changesDone) != 2 {
		t.Fatalf("ambos cambios deben cerrarse: %v", store.changesDone)
	}
}

func TestUnpaidHoldGetsOnePaymentNudge(t *testing.T) {
	z := zone(t)
	now := time.Date(2026, 12, 9, 13, 0, 0, 0, z)
	store := &fakeStore{holds: []ReservationContext{{
		Folio: "0b4c2a5e-1d2f-4a6b-9c8d-7e6f5a4b3c2d", StartsAt: now.Add(30 * time.Hour), GuestName: "Ana", GuestPhone: "+526181112233",
		Guests: 2, TableIDs: []int16{7}, Zone: "Terraza", UnitPriceMXN: 100, ExpiresAt: now.Add(9 * time.Minute),
	}}}
	sender := &fakeSender{}
	w := Worker{Store: store, Sender: sender, Zone: z, Now: func() time.Time { return now }, PublicURL: "https://lugano.test"}
	w.ProcessOnce(context.Background())
	w.ProcessOnce(context.Background())
	if len(sender.sent) != 1 {
		t.Fatalf("esperaba un solo aviso de pago pendiente, hubo %d", len(sender.sent))
	}
	for _, want := range []string{"*apartada*", "$100 MXN", "1:09 p. m.", "https://lugano.test/pago/0b4c2a5e"} {
		if !strings.Contains(sender.sent[0].body, want) {
			t.Errorf("falta %q:\n%s", want, sender.sent[0].body)
		}
	}
}
