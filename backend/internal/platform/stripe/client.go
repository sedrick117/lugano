package stripe

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"lugano/internal/features/payments"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed roots.pem
var digicertRootsPEM []byte

var (
	stripeTransportOnce sync.Once
	stripeTransport     http.RoundTripper
)

func defaultTransport() http.RoundTripper {
	stripeTransportOnce.Do(func() {
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(digicertRootsPEM)
		base := http.DefaultTransport.(*http.Transport).Clone()
		base.Proxy = nil
		base.TLSClientConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    pool,
		}
		stripeTransport = base
	})
	return stripeTransport
}

type Client struct {
	Token, PublicURL string
	HTTP             *http.Client
}
type session struct {
	ID, URL, Currency, Status string
	Reference                 string `json:"client_reference_id"`
	PaymentStatus             string `json:"payment_status"`
	Amount                    int64  `json:"amount_total"`
	Live                      bool   `json:"livemode"`
	Intent                    struct {
		ID               string `json:"id"`
		Status           string `json:"status"`
		LastPaymentError *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"last_payment_error"`
		Charge struct {
			Status             string `json:"status"`
			Created            int64
			Refunded, Disputed bool
			AmountRefunded     int64 `json:"amount_refunded"`
		} `json:"latest_charge"`
	} `json:"payment_intent"`
}

func (c Client) request(ctx context.Context, method, path string, form url.Values, key string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, "https://api.stripe.com/v1/"+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.Token, "")
	req.Header.Set("Stripe-Version", "2026-11-18.endive")
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second, Transport: defaultTransport()}
	} else if httpClient.Transport == nil {
		copyClient := *httpClient
		copyClient.Transport = defaultTransport()
		httpClient = &copyClient
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("Stripe devolvió HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}
func (c Client) CreateSession(ctx context.Context, o payments.Order) (payments.Session, error) {
	back := c.PublicURL + "/?reserva=" + url.QueryEscape(o.Folio)
	form := url.Values{"mode": {"payment"}, "allowed_payment_method_types[]": {"card"}, "locale": {"es"}, "client_reference_id": {o.Folio},
		"success_url": {back + "&session_id={CHECKOUT_SESSION_ID}"}, "cancel_url": {back},
		"line_items[0][quantity]": {strconv.Itoa(o.Tables)}, "line_items[0][price_data][currency]": {"mxn"},
		"line_items[0][price_data][unit_amount]": {strconv.Itoa(o.Unit * 100)}, "line_items[0][price_data][product_data][name]": {"Apartado de mesa · Lugano"}}
	var s session
	err := c.request(ctx, "POST", "checkout/sessions", form, "lugano-"+o.Folio, &s)
	if err != nil {
		return payments.Session{}, err
	}
	if s.Live || !strings.HasPrefix(s.ID, "cs_test_") || !strings.HasPrefix(s.URL, "https://checkout.stripe.com/") {
		return payments.Session{}, fmt.Errorf("Sesión de prueba inválida")
	}
	return payments.Session{ID: s.ID, URL: s.URL}, nil
}
func (c Client) Lookup(ctx context.Context, id string) (payments.Payment, error) {
	var s session
	err := c.request(ctx, "GET", "checkout/sessions/"+url.PathEscape(id)+"?expand[]=payment_intent.latest_charge", nil, "", &s)
	if err != nil {
		return payments.Payment{}, err
	}
	p := payments.Payment{ID: s.ID, Reference: s.Reference, Live: s.Live, Currency: strings.ToUpper(s.Currency), Amount: json.Number(fmt.Sprintf("%d.%02d", s.Amount/100, s.Amount%100)), Updated: time.Now().UTC(), Status: "pending"}
	charge := s.Intent.Charge
	switch {
	case charge.Disputed:
		p.Status = "charged_back"
	case charge.AmountRefunded > 0:
		p.Status = "refunded"
	case s.PaymentStatus == "paid" && charge.Created > 0:
		p.Status = "approved"
		t := time.Unix(charge.Created, 0)
		p.Approved = &t
	case s.Intent.LastPaymentError != nil || charge.Status == "failed":
		p.Status = "rejected"
	case s.Status == "expired":
		p.Status = "expired"
	}
	return p, nil
}
func (c Client) Expire(ctx context.Context, id string) error {
	var s struct{ Status string }
	if err := c.request(ctx, "GET", "checkout/sessions/"+url.PathEscape(id), nil, "", &s); err != nil {
		return err
	}
	if s.Status != "open" {
		return nil
	}
	return c.request(ctx, "POST", "checkout/sessions/"+url.PathEscape(id)+"/expire", nil, "", nil)
}
func (c Client) Refund(ctx context.Context, sessionID string) error {
	var s session
	if err := c.request(ctx, "GET", "checkout/sessions/"+url.PathEscape(sessionID)+"?expand[]=payment_intent", nil, "", &s); err != nil {
		return err
	}
	if s.Intent.ID == "" {
		return fmt.Errorf("Sesión sin intención de pago reembolsable")
	}
	form := url.Values{"payment_intent": {s.Intent.ID}}
	return c.request(ctx, "POST", "refunds", form, "lugano-refund-"+sessionID, nil)
}
func (c Client) SessionForIntent(ctx context.Context, id string) (string, error) {
	var list struct{ Data []struct{ ID string } }
	err := c.request(ctx, "GET", "checkout/sessions?payment_intent="+url.QueryEscape(id), nil, "", &list)
	if err != nil {
		return "", err
	}
	if len(list.Data) == 0 {
		return "", nil
	}
	return list.Data[0].ID, nil
}
