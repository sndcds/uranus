package exchange

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testECBCSV = `KEY,CURRENCY,TIME_PERIOD,OBS_VALUE
A.DKK.EUR.SP00.A,DKK,2026-12-18,7.4700
A.USD.EUR.SP00.A,USD,2026-12-18,1.1700
A.DKK.EUR.SP00.A,DKK,2026-12-17,7.4600
`

func TestParseECBRates(t *testing.T) {
	rates, err := parseECBRates(strings.NewReader(testECBCSV))
	if err != nil {
		t.Fatalf("parseECBRates() error: %v", err)
	}

	if len(rates) != 3 {
		t.Fatalf("expected 3 rates, got %d", len(rates))
	}

	expectedDate := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

	found := make(map[string]ExchangeRate)
	for _, rate := range rates {
		found[rate.Currency] = rate

		if !rate.Date.Equal(expectedDate) {
			t.Errorf(
				"unexpected date for %s: got %s, want %s",
				rate.Currency,
				rate.Date.Format("2006-01-02"),
				expectedDate.Format("2006-01-02"),
			)
		}
	}

	expectedRates := map[string]float64{
		"DKK": 7.47,
		"USD": 1.17,
		"EUR": 1,
	}

	for currency, expected := range expectedRates {
		rate, ok := found[currency]
		if !ok {
			t.Errorf("missing rate for %s", currency)
			continue
		}

		if rate.Rate != expected {
			t.Errorf(
				"unexpected rate for %s: got %f, want %f",
				currency,
				rate.Rate,
				expected,
			)
		}
	}
}

func TestParseECBRatesMissingColumn(t *testing.T) {
	csvData := `CURRENCY,TIME_PERIOD
DKK,2026-12-18
`

	_, err := parseECBRates(strings.NewReader(csvData))
	if err == nil {
		t.Fatal("expected an error for missing OBS_VALUE column")
	}
}

func TestParseECBRatesInvalidRate(t *testing.T) {
	testCases := []struct {
		name string
		rate string
	}{
		{name: "zero", rate: "0"},
		{name: "negative", rate: "-1"},
		{name: "NaN", rate: "NaN"},
		{name: "positive infinity", rate: "+Inf"},
		{name: "negative infinity", rate: "-Inf"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			csvData := fmt.Sprintf(
				"CURRENCY,TIME_PERIOD,OBS_VALUE\nDKK,2026-12-18,%s\n",
				testCase.rate,
			)

			_, err := parseECBRates(strings.NewReader(csvData))
			if err == nil {
				t.Fatalf("expected an error for rate %q", testCase.rate)
			}
		})
	}
}

func TestParseECBRatesInvalidDate(t *testing.T) {
	csvData := `CURRENCY,TIME_PERIOD,OBS_VALUE
DKK,not-a-date,7.47
`

	_, err := parseECBRates(strings.NewReader(csvData))
	if err == nil {
		t.Fatal("expected an error for invalid date")
	}
}

func TestParseECBRatesEmpty(t *testing.T) {
	csvData := "CURRENCY,TIME_PERIOD,OBS_VALUE\n"

	_, err := parseECBRates(strings.NewReader(csvData))
	if err == nil {
		t.Fatal("expected an error for empty exchange-rate data")
	}
}

func TestECBClientFetchRates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected HTTP method: got %s, want GET", r.Method)
		}

		w.Header().Set("Content-Type", "text/csv")
		_, _ = w.Write([]byte(testECBCSV))
	}))
	defer server.Close()

	client := NewECBClient(server.Client())
	client.url = server.URL

	rates, err := client.FetchRates(context.Background())
	if err != nil {
		t.Fatalf("FetchRates() error: %v", err)
	}

	if len(rates) != 3 {
		t.Fatalf("expected 3 rates, got %d", len(rates))
	}
}

func TestECBClientHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewECBClient(server.Client())
	client.url = server.URL

	_, err := client.FetchRates(context.Background())
	if err == nil {
		t.Fatal("expected an error for HTTP 503")
	}

	if !strings.Contains(err.Error(), "503") {
		t.Errorf("expected HTTP status in error, got: %v", err)
	}
}

func TestECBClientContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("server should not receive a request with an already canceled context")
	}))
	defer server.Close()

	client := NewECBClient(server.Client())
	client.url = server.URL

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.FetchRates(ctx)
	if err == nil {
		t.Fatal("expected an error for canceled context")
	}

	if !strings.Contains(err.Error(), "context canceled") {
		t.Errorf("expected context cancellation in error, got: %v", err)
	}
}
