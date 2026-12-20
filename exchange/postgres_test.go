package exchange

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create database pool: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("connect to test database: %v", err)
	}

	t.Cleanup(pool.Close)

	return pool
}

func TestStoreExchangeRates(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	date := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

	rates := []ExchangeRate{
		{
			Date:     date,
			Currency: "DKK",
			Rate:     7.4700,
		},
		{
			Date:     date,
			Currency: "USD",
			Rate:     1.1700,
		},
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		t.Fatalf("store exchange rates: %v", err)
	}

	for _, expected := range rates {
		var actual ExchangeRate

		err := tx.QueryRow(
			ctx,
			`
				SELECT date, currency, rate
				FROM uranus.exchange_rate
				WHERE date = $1 AND currency = $2
			`,
			expected.Date,
			expected.Currency,
		).Scan(
			&actual.Date,
			&actual.Currency,
			&actual.Rate,
		)
		if err != nil {
			t.Fatalf("read stored rate for %s: %v", expected.Currency, err)
		}

		if actual.Currency != expected.Currency {
			t.Errorf(
				"unexpected currency: got %s, want %s",
				actual.Currency,
				expected.Currency,
			)
		}

		if actual.Rate != expected.Rate {
			t.Errorf(
				"unexpected rate for %s: got %f, want %f",
				expected.Currency,
				actual.Rate,
				expected.Rate,
			)
		}
	}
}

func TestStoreExchangeRatesUpdatesExistingRate(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	date := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

	initialRate := ExchangeRate{
		Date:     date,
		Currency: "DKK",
		Rate:     7.4700,
	}

	updatedRate := ExchangeRate{
		Date:     date,
		Currency: "DKK",
		Rate:     7.4755,
	}

	if err := StoreExchangeRates(ctx, tx, []ExchangeRate{initialRate}); err != nil {
		t.Fatalf("store initial rate: %v", err)
	}

	if err := StoreExchangeRates(ctx, tx, []ExchangeRate{updatedRate}); err != nil {
		t.Fatalf("update existing rate: %v", err)
	}

	var actual float64

	err = tx.QueryRow(
		ctx,
		`
			SELECT rate
			FROM uranus.exchange_rate
			WHERE date = $1 AND currency = $2
		`,
		date,
		"DKK",
	).Scan(&actual)
	if err != nil {
		t.Fatalf("read updated rate: %v", err)
	}

	if actual != updatedRate.Rate {
		t.Errorf(
			"unexpected updated rate: got %f, want %f",
			actual,
			updatedRate.Rate,
		)
	}
}

func TestStoreExchangeRatesEmpty(t *testing.T) {
	// An empty slice should not require a database transaction.
	err := StoreExchangeRates(
		context.Background(),
		nil,
		nil,
	)

	if err != nil {
		t.Fatalf("expected no error for empty rates, got: %v", err)
	}
}

func TestGetExchangeRate(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	rates := []ExchangeRate{
		{
			Date:     time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
			Currency: "DKK",
			Rate:     7.4600,
		},
		{
			Date:     time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
			Currency: "DKK",
			Rate:     7.4755,
		},
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		t.Fatalf("store exchange rates: %v", err)
	}

	tests := []struct {
		name     string
		date     time.Time
		wantDate string
		wantRate float64
	}{
		{
			name:     "latest rate on requested date",
			date:     time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
			wantDate: "2026-12-18",
			wantRate: 7.4755,
		},
		{
			name:     "previous rate when requested date has no rate",
			date:     time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC),
			wantDate: "2026-12-15",
			wantRate: 7.4600,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rate, err := GetExchangeRate(
				ctx,
				tx,
				"DKK",
				test.date,
			)
			if err != nil {
				t.Fatalf("get exchange rate: %v", err)
			}

			if rate.Date.Format("2006-01-02") != test.wantDate {
				t.Errorf(
					"unexpected date: got %s, want %s",
					rate.Date.Format("2006-01-02"),
					test.wantDate,
				)
			}

			if rate.Rate != test.wantRate {
				t.Errorf(
					"unexpected rate: got %f, want %f",
					rate.Rate,
					test.wantRate,
				)
			}

			if rate.Currency != "DKK" {
				t.Errorf(
					"unexpected currency: got %s, want DKK",
					rate.Currency,
				)
			}
		})
	}

	// No rate should be returned before the first available date.
	_, err = GetExchangeRate(
		ctx,
		tx,
		"DKK",
		time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC),
	)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestGetLatestExchangeRate(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	rates := []ExchangeRate{
		{
			Date:     time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
			Currency: "DKK",
			Rate:     7.4600,
		},
		{
			Date:     time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
			Currency: "DKK",
			Rate:     7.4755,
		},
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		t.Fatalf("store exchange rates: %v", err)
	}

	rate, err := GetLatestExchangeRate(ctx, tx, "DKK")
	if err != nil {
		t.Fatalf("get latest exchange rate: %v", err)
	}

	if rate.Date.Format("2006-01-02") != "2026-12-18" {
		t.Errorf(
			"unexpected date: got %s, want 2026-12-18",
			rate.Date.Format("2006-01-02"),
		)
	}

	if rate.Rate != 7.4755 {
		t.Errorf(
			"unexpected rate: got %f, want 7.4755",
			rate.Rate,
		)
	}

	if rate.Currency != "DKK" {
		t.Errorf(
			"unexpected currency: got %s, want DKK",
			rate.Currency,
		)
	}

	// An unknown currency should return pgx.ErrNoRows.
	_, err = GetLatestExchangeRate(ctx, tx, "XYZ")

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestGetExchangeRatesCommonDate(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	rates := []ExchangeRate{
		{
			Date:     time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
			Currency: "DKK",
			Rate:     7.4600,
		},
		{
			Date:     time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
			Currency: "DKK",
			Rate:     7.4755,
		},
		{
			Date:     time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
			Currency: "USD",
			Rate:     1.1700,
		},
		{
			Date:     time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC),
			Currency: "DKK",
			Rate:     7.4800,
		},
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		t.Fatalf("store exchange rates: %v", err)
	}

	result, err := GetExchangeRates(
		ctx,
		tx,
		[]string{"DKK", "USD"},
		time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("get exchange rates: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("unexpected number of rates: got %d, want 2", len(result))
	}

	for currency, expectedRate := range map[string]float64{
		"DKK": 7.4755,
		"USD": 1.1700,
	} {
		actual, exists := result[currency]
		if !exists {
			t.Errorf("missing rate for %s", currency)
			continue
		}

		if actual.Rate != expectedRate {
			t.Errorf(
				"unexpected %s rate: got %f, want %f",
				currency,
				actual.Rate,
				expectedRate,
			)
		}

		if actual.Date.Format("2006-01-02") != "2026-12-18" {
			t.Errorf(
				"unexpected reference date for %s: got %s",
				currency,
				actual.Date.Format("2006-01-02"),
			)
		}
	}
}

func TestGetExchangeRatesNoCommonDate(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	date := time.Date(2098, 1, 15, 0, 0, 0, 0, time.UTC)

	rates := []ExchangeRate{
		{
			Date:     date,
			Currency: "DKK",
			Rate:     7.4600,
		},
		{
			Date:     date,
			Currency: "USD",
			Rate:     1.1700,
		},
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		t.Fatalf("store exchange rates: %v", err)
	}

	_, err = GetExchangeRates(
		ctx,
		tx,
		[]string{"DKK", "USD"},
		time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
	)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected pgx.ErrNoRows, got %v", err)
	}
}
