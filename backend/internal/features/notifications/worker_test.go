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
	f.sent = append(f.sent, struct{ to, body string }{to: to, body: body})
	return "wa-msg-123", nil
}

type recorded struct {
	folio, kind, recipient, body, status, extID, errMsg string
}

type fakeStore struct {
	alerts    []ReservationContext
	reminders []ReservationContext
	results   []recorded
}

func (f *fakeStore) ListPendingOwnerAlerts(_ context.Context, _ int) ([]ReservationContext, error) {
	return f.alerts, nil
}

func (f *fakeStore) ListPendingClientReminders(_ context.Context, _ time.Time, _ int) ([]ReservationContext, error) {
	return f.reminders, nil
}

func (f *fakeStore) RecordResult(_ context.Context, folio, kind, recipient, body, status, externalID, errMsg string) error {
	f.results = append(f.results, recorded{folio, kind, recipient, body, status, externalID, errMsg})
	return nil
}

func (f *fakeStore) ListRecent(_ context.Context, _ int) ([]NotificationRecord, error) {
	return nil, nil
}

func (f *fakeStore) GetByID(_ context.Context, _ int64) (NotificationRecord, error) {
	return NotificationRecord{}, nil
}

func (f *fakeStore) UpdateRetryResult(_ context.Context, _ int64, _, _, _ string) error {
	return nil
}

func TestWorkerSendsOwnerAlertAndClientReminder(t *testing.T) {
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	startsAt := time.Date(2026, 12, 10, 20, 0, 0, 0, zone)
	store := &fakeStore{
		alerts: []ReservationContext{{
			Folio:        "folio-1",
			StartsAt:     startsAt,
			GuestName:    "Ana Pérez",
			GuestPhone:   "+526181112233",
			Guests:       4,
			TableIDs:     []int16{2, 3},
			UnitPriceMXN: 100,
			Occasion:     "Aniversario",
		}},
		reminders: []ReservationContext{{
			Folio:          "folio-2",
			StartsAt:       startsAt,
			GuestName:      "Carlos Ruiz",
			GuestPhone:     "+526184445566",
			Guests:         2,
			TableIDs:       []int16{5},
			UnitPriceMXN:   100,
			ContactAddress: "Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque",
		}},
	}
	sender := &fakeSender{}
	w := Worker{
		Store:      store,
		Sender:     sender,
		Zone:       zone,
		Now:        func() time.Time { return startsAt.Add(-90 * time.Minute) },
		OwnerPhone: "+526189990000",
		PublicURL:  "http://127.0.0.1:8786",
	}

	w.ProcessOnce(context.Background())

	if len(sender.sent) != 2 {
		t.Fatalf("esperaba 2 mensajes enviados, obtuve %d", len(sender.sent))
	}
	ownerMsg := sender.sent[0]
	if ownerMsg.to != "+526189990000" {
		t.Fatalf("destinatario dueño inesperado: %s", ownerMsg.to)
	}
	for _, want := range []string{"folio-1", "Ana Pérez", "20:00", "*Invitados:* 4", "Mesa 2, Mesa 3", "$200 MXN"} {
		if !strings.Contains(ownerMsg.body, want) {
			t.Errorf("el aviso al dueño no contiene %q:\n%s", want, ownerMsg.body)
		}
	}

	clientMsg := sender.sent[1]
	if clientMsg.to != "+526184445566" {
		t.Fatalf("destinatario cliente inesperado: %s", clientMsg.to)
	}
	for _, want := range []string{"Carlos Ruiz", "20:00", "Mesa 5", "*Invitados:* 2", "Blvd. Guadiana L18 y L19"} {
		if !strings.Contains(clientMsg.body, want) {
			t.Errorf("el recordatorio al cliente no contiene %q:\n%s", want, clientMsg.body)
		}
	}
}

func TestWorkerRecordsFailureWithoutPanic(t *testing.T) {
	store := &fakeStore{
		reminders: []ReservationContext{{
			Folio:      "folio-err",
			StartsAt:   time.Now().Add(time.Hour),
			GuestName:  "Luis",
			GuestPhone: "+526180001122",
			Guests:     2,
			TableIDs:   []int16{1},
		}},
	}
	sender := &fakeSender{err: errors.New("puente caído")}
	w := Worker{Store: store, Sender: sender}

	w.ProcessOnce(context.Background())

	if len(store.results) != 1 {
		t.Fatalf("esperaba 1 resultado registrado, obtuve %d", len(store.results))
	}
	if store.results[0].status != "failed" || !strings.Contains(store.results[0].errMsg, "puente caído") {
		t.Fatalf("resultado inesperado: %+v", store.results[0])
	}
}
