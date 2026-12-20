package exchange

import (
	"fmt"
	"math"
)

// Convert converts an amount from one currency to another.
//
// Exchange rates are expressed relative to EUR:
//
//	1 EUR = rate currency
//
// Therefore:
//
//	amount_to = amount_from / from_rate * to_rate
func Convert(
	amount float64,
	from_rate ExchangeRate,
	to_rate ExchangeRate,
) (float64, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, fmt.Errorf("invalid amount: %v", amount)
	}

	if err := validateExchangeRate(from_rate); err != nil {
		return 0, fmt.Errorf("invalid source exchange rate: %w", err)
	}

	if err := validateExchangeRate(to_rate); err != nil {
		return 0, fmt.Errorf("invalid target exchange rate: %w", err)
	}

	if from_rate.Date.IsZero() || to_rate.Date.IsZero() {
		return 0, fmt.Errorf("exchange rate date is missing")
	}

	if from_rate.Date.Format("2006-01-02") !=
		to_rate.Date.Format("2006-01-02") {
		return 0, fmt.Errorf(
			"exchange rates have different reference dates: %s and %s",
			from_rate.Date.Format("2006-01-02"),
			to_rate.Date.Format("2006-01-02"),
		)
	}

	result := amount / from_rate.Rate * to_rate.Rate

	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, fmt.Errorf("conversion result is not finite")
	}

	return result, nil
}

func validateExchangeRate(rate ExchangeRate) error {
	if err := validateCurrencyCode(rate.Currency); err != nil {
		return err
	}

	if math.IsNaN(rate.Rate) || math.IsInf(rate.Rate, 0) || rate.Rate <= 0 {
		return fmt.Errorf(
			"invalid rate %v for currency %s",
			rate.Rate,
			rate.Currency,
		)
	}

	return nil
}

func validateCurrencyCode(currency string) error {
	if len(currency) != 3 {
		return fmt.Errorf("invalid currency code %q", currency)
	}

	for _, char := range currency {
		if char < 'A' || char > 'Z' {
			return fmt.Errorf("invalid currency code %q", currency)
		}
	}

	return nil
}
