package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"currency_converter/pkg/converter"
)

func TestParseConvertPath_InvalidQuantity(t *testing.T) {
	for _, quantity := range []string{
		"NaN", "nan", "Inf", "+Inf", "-Inf", "Infinity", "+Infinity", "-Infinity",
		"1e309", "not-a-number",
	} {
		t.Run(quantity, func(t *testing.T) {
			_, _, _, err := parseConvertPath("/convert/USD/EUR/" + quantity)
			if err == nil || err.Error() != "invalid quantity" {
				t.Fatalf("expected invalid quantity error, got %v", err)
			}
		})
	}
}

func TestParseConvertPath_FiniteQuantity(t *testing.T) {
	for _, tc := range []struct {
		quantity string
		want     float64
	}{
		{"12.5", 12.5},
		{"0", 0},
		{"-12.5", -12.5},
		{"1e3", 1000},
	} {
		t.Run(tc.quantity, func(t *testing.T) {
			from, to, qty, err := parseConvertPath("/convert/usd/eur/" + tc.quantity)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if from != "USD" || to != "EUR" || qty != tc.want {
				t.Errorf("got (%s, %s, %v), want (USD, EUR, %v)", from, to, qty, tc.want)
			}
		})
	}
}

type stubRateFetcher struct {
	calls int
}

func (f *stubRateFetcher) FetchRate(_ context.Context, _, _ string) (float64, error) {
	f.calls++
	return 2.5, nil
}

func TestNewHandler_NonFiniteQuantity(t *testing.T) {
	for _, quantity := range []string{"NaN", "Inf", "+Inf", "-Inf", "Infinity", "+Infinity", "-Infinity", "%2BInf"} {
		for _, format := range []string{"json", "text"} {
			t.Run(quantity+"/"+format, func(t *testing.T) {
				fetcher := &stubRateFetcher{}
				handler := NewHandler(converter.New(fetcher))
				request := httptest.NewRequest(http.MethodGet, "/convert/USD/EUR/"+quantity+"?format="+format, nil)
				response := httptest.NewRecorder()

				handler.ServeHTTP(response, request)

				if response.Code != http.StatusBadRequest {
					t.Errorf("expected status %d, got %d", http.StatusBadRequest, response.Code)
				}
				if got := response.Body.String(); got != "invalid quantity\n" {
					t.Errorf("expected invalid quantity response, got %q", got)
				}
				if fetcher.calls != 0 {
					t.Errorf("expected no rate lookup, got %d calls", fetcher.calls)
				}
			})
		}
	}
}

func TestNewHandler_FiniteQuantity(t *testing.T) {
	fetcher := &stubRateFetcher{}
	handler := NewHandler(converter.New(fetcher))
	request := httptest.NewRequest(http.MethodGet, "/convert/USD/EUR/10", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("expected application/json, got %q", got)
	}
	var got struct {
		Result   float64 `json:"result"`
		From     string  `json:"from"`
		To       string  `json:"to"`
		FromRate float64 `json:"from_rate"`
		ToRate   float64 `json:"to_rate"`
		Quantity float64 `json:"quantity"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if got.Result != 25 || got.From != "USD" || got.To != "EUR" || got.FromRate != 2.5 || got.ToRate != 0.4 || got.Quantity != 10 {
		t.Errorf("unexpected conversion response: %+v", got)
	}
	if fetcher.calls != 1 {
		t.Errorf("expected one rate lookup, got %d calls", fetcher.calls)
	}
}
