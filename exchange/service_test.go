package exchange

import (
	"context"
	"testing"
	"time"
)

func TestConvertCurrency(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	date := time.Date(2097, 5, 15, 0, 0, 0, 0, time.UTC)

	rates := []ExchangeRate{
		{
			Date:     date,
			Currency: "QAA",
			Rate:     7.4755,
		},
		{
			Date:     date,
			Currency: "QAB",
			Rate:     1.17,
		},
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		t.Fatalf("store exchange rates: %v", err)
	}

	tests := []struct {
		name      string
		amount    float64
		from      string
		to        string
		want      float64
		tolerance float64
	}{
		{
			name:      "QAA to QAB",
			amount:    100,
			from:      "QAA",
			to:        "QAB",
			want:      100 / 7.4755 * 1.17,
			tolerance: 0.0000001,
		},
		{
			name:      "QAA to same currency",
			amount:    100,
			from:      "QAA",
			to:        "QAA",
			want:      100,
			tolerance: 0,
		},
		{
			name:      "QAB to QAA",
			amount:    100,
			from:      "QAB",
			to:        "QAA",
			want:      100 / 1.17 * 7.4755,
			tolerance: 0.0000001,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ConvertCurrency(
				ctx,
				tx,
				test.amount,
				test.from,
				test.to,
				date,
			)
			if err != nil {
				t.Fatalf("convert currency: %v", err)
			}

			if difference := got - test.want; difference < -test.tolerance || difference > test.tolerance {
				t.Errorf("got %f, want %f", got, test.want)
			}
		})
	}
}

func TestConvertCurrencyNoCommonDate(t *testing.T) {
	pool := newTestDB(t)

	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	date := time.Date(2096, 5, 15, 0, 0, 0, 0, time.UTC)

	rates := []ExchangeRate{
		{
			Date:     date,
			Currency: "QAC",
			Rate:     7.4755,
		},
		{
			Date:     date.AddDate(0, 0, 1),
			Currency: "QAD",
			Rate:     1.17,
		},
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		t.Fatalf("store exchange rates: %v", err)
	}

	_, err = ConvertCurrency(
		ctx,
		tx,
		100,
		"QAC",
		"QAD",
		date.AddDate(0, 0, 2),
	)
	if err == nil {
		t.Fatal("expected an error for currencies without a common reference date")
	}
}
