package exchange

import (
	"fmt"
	"math"
	"strings"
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

	return amount / from_rate.Rate * to_rate.Rate, nil
}

func validateExchangeRate(rate ExchangeRate) error {
	currency := strings.TrimSpace(rate.Currency)

	if len(currency) != 3 || currency != strings.ToUpper(currency) {
		return fmt.Errorf("invalid currency code %q", rate.Currency)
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
