package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"testing"
	"time"
)

type fakeGateway struct {
	p   Payment
	err error
}

func (f fakeGateway) CreateSession(context.Context, Order) (Session, error) {
	return Session{URL: "sandbox"}, f.err
}
func (f fakeGateway) Lookup(context.Context, string) (Payment, error) { return f.p, f.err }

type fakeLedger struct{ calls int }

func (f *fakeLedger) Checkout(ctx context.Context, folio string, fn func(context.Context, Order) (Session, error)) (string, error) {
	session, err := fn(ctx, Order{Folio: folio})
	return session.URL, err
}
func (f *fakeLedger) Record(context.Context, Payment) error { f.calls++; return nil }
func TestCheckout(t *testing.T) {
	l := &fakeLedger{}
	s := Service{Ledger: l}
	if _, err := s.Start(context.Background(), "ref"); err != ErrSetup {
		t.Fatal(err)
	}
	s.Gateway = fakeGateway{}
	if link, err := s.Start(context.Background(), "ref"); err != nil || link != "sandbox" {
		t.Fatal(link, err)
	}
	s.Gateway = fakeGateway{err: errors.New("offline")}
	if _, err := s.Start(context.Background(), "ref"); err == nil {
		t.Fatal("expected gateway error")
	}
}
func TestSync(t *testing.T) {
	l := &fakeLedger{}
	g := fakeGateway{p: Payment{ID: "1", Reference: "ref", Amount: "100", Updated: time.Now()}}
	s := Service{Gateway: g, Ledger: l}
	ctx := context.Background()
	if s.Sync(ctx, "1", "ref") != nil || l.calls != 1 {
		t.Fatal("missing record")
	}
	if s.Sync(ctx, "1", "other") == nil || l.calls != 1 {
		t.Fatal("wrong reference")
	}
	g.p.Live = true
	s.Gateway = g
	if s.Sync(ctx, "1", "ref") == nil {
		t.Fatal("live payment")
	}
}
func TestSignature(t *testing.T) {
	mac := hmac.New(sha256.New, []byte("secret"))
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	body := []byte("event")
	mac.Write([]byte(ts + "."))
	mac.Write(body)
	h := "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
	if !validSignature("secret", body, h) || validSignature("secret", []byte("changed"), h) {
		t.Fatal("signature")
	}
}
