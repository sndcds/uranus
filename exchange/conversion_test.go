package exchange

import (
	"math"
	"testing"
	"time"
)

func TestConvert(t *testing.T) {
	date := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

	dkk := ExchangeRate{
		Date:     date,
		Currency: "DKK",
		Rate:     7.4755,
	}

	usd := ExchangeRate{
		Date:     date,
		Currency: "USD",
		Rate:     1.17,
	}

	eur := ExchangeRate{
		Date:     date,
		Currency: "EUR",
		Rate:     1,
	}

	tests := []struct {
		name      string
		amount    float64
		from      ExchangeRate
		to        ExchangeRate
		want      float64
		tolerance float64
	}{
		{
			name:      "DKK to EUR",
			amount:    100,
			from:      dkk,
			to:        eur,
			want:      100 / 7.4755,
			tolerance: 0.0000001,
		},
		{
			name:      "EUR to DKK",
			amount:    100,
			from:      eur,
			to:        dkk,
			want:      747.55,
			tolerance: 0.0000001,
		},
		{
			name:      "DKK to USD",
			amount:    100,
			from:      dkk,
			to:        usd,
			want:      100 / 7.4755 * 1.17,
			tolerance: 0.0000001,
		},
		{
			name:      "same currency",
			amount:    100,
			from:      dkk,
			to:        dkk,
			want:      100,
			tolerance: 0,
		},
		{
			name:      "zero amount",
			amount:    0,
			from:      dkk,
			to:        usd,
			want:      0,
			tolerance: 0,
		},
		{
			name:      "negative amount",
			amount:    -100,
			from:      dkk,
			to:        eur,
			want:      -100 / 7.4755,
			tolerance: 0.0000001,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Convert(test.amount, test.from, test.to)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if math.Abs(got-test.want) > test.tolerance {
				t.Errorf("got %f, want %f", got, test.want)
			}
		})
	}
}

func TestConvertInvalidInput(t *testing.T) {
	date := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

	valid := ExchangeRate{
		Date:     date,
		Currency: "EUR",
		Rate:     1,
	}

	tests := []struct {
		name   string
		amount float64
		from   ExchangeRate
		to     ExchangeRate
	}{
		{
			name:   "NaN amount",
			amount: math.NaN(),
			from:   valid,
			to:     valid,
		},
		{
			name:   "positive infinite amount",
			amount: math.Inf(1),
			from:   valid,
			to:     valid,
		},
		{
			name:   "negative infinite amount",
			amount: math.Inf(-1),
			from:   valid,
			to:     valid,
		},
		{
			name:   "zero source rate",
			amount: 100,
			from:   ExchangeRate{Date: date, Currency: "DKK", Rate: 0},
			to:     valid,
		},
		{
			name:   "negative source rate",
			amount: 100,
			from:   ExchangeRate{Date: date, Currency: "DKK", Rate: -1},
			to:     valid,
		},
		{
			name:   "NaN source rate",
			amount: 100,
			from:   ExchangeRate{Date: date, Currency: "DKK", Rate: math.NaN()},
			to:     valid,
		},
		{
			name:   "infinite target rate",
			amount: 100,
			from:   valid,
			to:     ExchangeRate{Date: date, Currency: "USD", Rate: math.Inf(1)},
		},
		{
			name:   "invalid source currency",
			amount: 100,
			from:   ExchangeRate{Date: date, Currency: "DKK ", Rate: 1},
			to:     valid,
		},
		{
			name:   "lowercase currency",
			amount: 100,
			from:   ExchangeRate{Date: date, Currency: "dkk", Rate: 1},
			to:     valid,
		},
		{
			name:   "currency containing digit",
			amount: 100,
			from:   ExchangeRate{Date: date, Currency: "US1", Rate: 1},
			to:     valid,
		},
		{
			name:   "invalid target currency",
			amount: 100,
			from:   valid,
			to:     ExchangeRate{Date: date, Currency: "US", Rate: 1},
		},
		{
			name:   "overflow result",
			amount: math.MaxFloat64,
			from:   ExchangeRate{Date: date, Currency: "EUR", Rate: 1},
			to:     ExchangeRate{Date: date, Currency: "USD", Rate: math.MaxFloat64},
		},
		{
			name:   "missing source date",
			amount: 100,
			from:   ExchangeRate{Currency: "EUR", Rate: 1},
			to:     valid,
		},
		{
			name:   "missing target date",
			amount: 100,
			from:   valid,
			to:     ExchangeRate{Currency: "USD", Rate: 1.17},
		},
		{
			name:   "different reference dates",
			amount: 100,
			from: ExchangeRate{
				Date:     date,
				Currency: "DKK",
				Rate:     7.4755,
			},
			to: ExchangeRate{
				Date:     date.AddDate(0, 0, 2),
				Currency: "USD",
				Rate:     1.17,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Convert(test.amount, test.from, test.to)
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
