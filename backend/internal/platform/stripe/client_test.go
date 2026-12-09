package stripe

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"lugano/internal/features/payments"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCreateSessionUsesSupportedPaymentMethodParameter(t *testing.T) {
	var gotPaymentMethod bool
	var gotInvalidParameter bool
	client := Client{
		Token:     "sk_test_example",
		PublicURL: "http://127.0.0.1:8786",
		HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				return nil, err
			}
			form, err := url.ParseQuery(string(body))
			if err != nil {
				return nil, err
			}
			gotPaymentMethod = form.Get("allowed_payment_method_types[]") == "card"
			gotInvalidParameter = form.Has("payment_method_types[]")
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"id":"cs_test_example","url":"https://checkout.stripe.com/c/pay/cs_test_example"}`)),
				Header:     make(http.Header),
				Request:    r,
			}, nil
		})},
	}

	_, err := client.CreateSession(context.Background(), payments.Order{Folio: "folio", Unit: 100, Tables: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !gotPaymentMethod || gotInvalidParameter {
		t.Fatalf("unexpected payment method parameters: supported=%v invalid=%v", gotPaymentMethod, gotInvalidParameter)
	}
}
