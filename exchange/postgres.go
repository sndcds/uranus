package exchange

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// StoreExchangeRates stores exchange rates in PostgreSQL.
//
// Existing rates for the same date and currency are updated.
//
// The function does not commit or roll back the supplied transaction.
// If an error occurs, the caller is responsible for rolling back
// the transaction.
func StoreExchangeRates(
	ctx context.Context,
	tx pgx.Tx,
	rates []ExchangeRate,
) error {
	if len(rates) == 0 {
		return nil
	}

	// Validate all rates before starting the batch.
	seen := make(map[string]struct{}, len(rates))

	for i, rate := range rates {
		if rate.Date.IsZero() {
			return fmt.Errorf(
				"exchange rate at index %d has no date",
				i,
			)
		}

		if err := validateExchangeRate(rate); err != nil {
			return fmt.Errorf(
				"invalid exchange rate at index %d: %w",
				i,
				err,
			)
		}

		key := rate.Date.Format("2006-01-02") + ":" + rate.Currency

		if _, exists := seen[key]; exists {
			return fmt.Errorf(
				"duplicate exchange rate for %s on %s",
				rate.Currency,
				rate.Date.Format("2006-01-02"),
			)
		}

		seen[key] = struct{}{}
	}

	const query = `
		INSERT INTO uranus.exchange_rate (
			date,
			currency,
			rate,
			source
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (date, currency)
		DO UPDATE SET
			rate = EXCLUDED.rate,
			source = EXCLUDED.source
	`

	batch := &pgx.Batch{}

	for _, rate := range rates {
		batch.Queue(
			query,
			rate.Date,
			rate.Currency,
			rate.Rate,
			"ECB",
		)
	}

	results := tx.SendBatch(ctx, batch)

	for range rates {
		if _, err := results.Exec(); err != nil {
			closeErr := results.Close()

			if closeErr != nil {
				return fmt.Errorf(
					"execute exchange rate batch: %w (also failed to close batch: %v)",
					err,
					closeErr,
				)
			}

			return fmt.Errorf("execute exchange rate batch: %w", err)
		}
	}

	if err := results.Close(); err != nil {
		return fmt.Errorf("close exchange rate batch: %w", err)
	}

	return nil
}

// GetExchangeRates returns exchange rates for all requested currencies
// using the latest common reference date on or before the given date.
//
// All returned rates have the same reference date.
//
// If no common reference date exists, pgx.ErrNoRows is returned.
// An empty currency list returns an empty map.
func GetExchangeRates(
	ctx context.Context,
	tx pgx.Tx,
	currencies []string,
	date time.Time,
) (map[string]ExchangeRate, error) {
	rates := make(map[string]ExchangeRate)

	if len(currencies) == 0 {
		return rates, nil
	}

	if date.IsZero() {
		return nil, fmt.Errorf("exchange rate date is missing")
	}

	if tx == nil {
		return nil, fmt.Errorf("database transaction is nil")
	}

	// Validate and remove duplicate currency codes.
	uniqueCurrencies := make([]string, 0, len(currencies))
	seen := make(map[string]struct{}, len(currencies))

	for _, currency := range currencies {
		if err := validateCurrencyCode(currency); err != nil {
			return nil, fmt.Errorf("invalid currency %q: %w", currency, err)
		}

		if _, exists := seen[currency]; exists {
			continue
		}

		seen[currency] = struct{}{}
		uniqueCurrencies = append(uniqueCurrencies, currency)
	}

	const query = `
		WITH requested AS (
			SELECT DISTINCT currency
			FROM unnest($1::text[]) AS input(currency)
		),
		common_date AS (
			SELECT er.date
			FROM uranus.exchange_rate er
			JOIN requested r ON r.currency = er.currency
			WHERE er.date <= $2
			GROUP BY er.date
			HAVING COUNT(DISTINCT er.currency) = (
				SELECT COUNT(*) FROM requested
			)
			ORDER BY er.date DESC
			LIMIT 1
		)
		SELECT
			er.date,
			er.currency,
			er.rate
		FROM uranus.exchange_rate er
		JOIN common_date cd ON cd.date = er.date
		JOIN requested r ON r.currency = er.currency
		ORDER BY er.currency
	`

	rows, err := tx.Query(
		ctx,
		query,
		uniqueCurrencies,
		date,
	)
	if err != nil {
		return nil, fmt.Errorf("get exchange rates: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var rate ExchangeRate

		if err := rows.Scan(
			&rate.Date,
			&rate.Currency,
			&rate.Rate,
		); err != nil {
			return nil, fmt.Errorf("scan exchange rate: %w", err)
		}

		rates[rate.Currency] = rate
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read exchange rates: %w", err)
	}

	if len(rates) == 0 {
		return nil, pgx.ErrNoRows
	}

	return rates, nil
}

// GetExchangeRate returns the latest available exchange rate for the
// specified currency on or before the given date.
//
// The rate is expressed as:
//
//	1 EUR = rate currency
//
// For example:
//
//	DKK 7.4755
//
// If date falls on a weekend or ECB holiday, the most recent available
// rate before that date is returned.
func GetExchangeRate(
	ctx context.Context,
	tx pgx.Tx,
	currency string,
	date time.Time,
) (*ExchangeRate, error) {

	if err := validateCurrencyCode(currency); err != nil {
		return nil, fmt.Errorf("invalid currency: %w", err)
	}

	if date.IsZero() {
		return nil, fmt.Errorf("exchange rate date is missing")
	}

	const query = `
		SELECT
			date,
			currency,
			rate
		FROM uranus.exchange_rate
		WHERE currency = $1
		  AND date <= $2
		ORDER BY date DESC
		LIMIT 1
	`

	var rate ExchangeRate

	err := tx.QueryRow(
		ctx,
		query,
		currency,
		date,
	).Scan(
		&rate.Date,
		&rate.Currency,
		&rate.Rate,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get exchange rate for %s on %s: %w",
			currency,
			date.Format("2006-01-02"),
			err,
		)
	}

	return &rate, nil
}

// GetLatestExchangeRate returns the most recently stored exchange rate
// for the specified currency.
func GetLatestExchangeRate(
	ctx context.Context,
	tx pgx.Tx,
	currency string,
) (*ExchangeRate, error) {

	if err := validateCurrencyCode(currency); err != nil {
		return nil, fmt.Errorf("invalid currency: %w", err)
	}

	const query = `
		SELECT
			date,
			currency,
			rate
		FROM uranus.exchange_rate
		WHERE currency = $1
		ORDER BY date DESC
		LIMIT 1
	`

	var rate ExchangeRate

	err := tx.QueryRow(
		ctx,
		query,
		currency,
	).Scan(
		&rate.Date,
		&rate.Currency,
		&rate.Rate,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get latest exchange rate for %s: %w",
			currency,
			err,
		)
	}

	return &rate, nil
}
