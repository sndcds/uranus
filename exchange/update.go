package exchange

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// FetchExchangeRates fetches the latest ECB reference rates.
//
// No database transaction is required.
func FetchExchangeRates(ctx context.Context) ([]ExchangeRate, error) {
	rates, err := FetchECBRates(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch ECB rates: %w", err)
	}

	return rates, nil
}

// UpdateExchangeRates fetches the latest ECB reference rates
// and stores them in the database.
//
// This function is retained for compatibility.
// Prefer FetchExchangeRates and StoreExchangeRates separately
// when controlling the database transaction.
func UpdateExchangeRates(
	ctx context.Context,
	tx pgx.Tx,
) ([]ExchangeRate, error) {
	rates, err := FetchExchangeRates(ctx)
	if err != nil {
		return nil, err
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		return nil, fmt.Errorf("store ECB rates: %w", err)
	}

	return rates, nil
}
