package payments

import (
	"context"
	"testing"
	"time"
)

type finder []string

func (f finder) PaymentIDs(context.Context, string) ([]string, error) { return []string(f), nil }
func TestReconcile(t *testing.T) {
	l := &fakeLedger{}
	s := Service{Gateway: fakeGateway{p: Payment{ID: "1", Reference: "r", Amount: "100", Updated: time.Now()}}, Ledger: l}
	if err := s.Reconcile(context.Background(), finder{"1"}, "r"); err != nil || l.calls != 1 {
		t.Fatal(err)
	}
	if err := s.Reconcile(context.Background(), finder{"2"}, "r"); err == nil || l.calls != 1 {
		t.Fatal("mismatched payment")
	}
}
