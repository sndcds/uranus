package exchange

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// UpdateExchangeRates fetches the latest ECB reference rates
// and stores them in the database.
func UpdateExchangeRates(
	ctx context.Context,
	tx pgx.Tx,
) ([]ExchangeRate, error) {
	rates, err := FetchECBRates(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch ECB rates: %w", err)
	}

	if err := StoreExchangeRates(ctx, tx, rates); err != nil {
		return nil, fmt.Errorf("store ECB rates: %w", err)
	}

	return rates, nil
}
