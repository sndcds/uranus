package exchange

import (
	"context"
	"os"
	"testing"
	"time"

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
