package exchange

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ConvertCurrency converts an amount between two currencies using
// exchange rates from the latest common reference date on or before date.
func ConvertCurrency(
	ctx context.Context,
	tx pgx.Tx,
	amount float64,
	fromCurrency string,
	toCurrency string,
	date time.Time,
) (float64, error) {
	rates, err := GetExchangeRates(
		ctx,
		tx,
		[]string{fromCurrency, toCurrency},
		date,
	)
	if err != nil {
		return 0, fmt.Errorf("get exchange rates: %w", err)
	}

	fromRate, exists := rates[fromCurrency]
	if !exists {
		return 0, fmt.Errorf("source exchange rate for %s not found", fromCurrency)
	}

	toRate, exists := rates[toCurrency]
	if !exists {
		return 0, fmt.Errorf("target exchange rate for %s not found", toCurrency)
	}

	result, err := Convert(amount, fromRate, toRate)
	if err != nil {
		return 0, fmt.Errorf("convert currency: %w", err)
	}

	return result, nil
}
