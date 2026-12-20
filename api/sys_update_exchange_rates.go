package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/exchange"
)

// AdminUpdateExchangeRates updates the stored ECB reference rates.
func (h *ApiHandler) AdminUpdateExchangeRates(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-exchange-rates")
	ctx := gc.Request.Context()

	// Fetch rates before opening a database transaction.
	rates, err := exchange.FetchExchangeRates(ctx)
	if err != nil {
		err = fmt.Errorf("fetch exchange rates: %w", err)

		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.Error(http.StatusBadGateway, err.Error())
		return
	}

	if len(rates) == 0 {
		err := fmt.Errorf("ECB returned no exchange rates")

		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.Error(http.StatusBadGateway, err.Error())
		return
	}

	// Only the database operation runs inside the transaction.
	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		if err := exchange.StoreExchangeRates(ctx, tx, rates); err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("store exchange rates: %w", err),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.Success(http.StatusOK, gin.H{
		"imported_rates": len(rates),
		"rate_date":      rates[0].Date.Format("2006-01-02"),
	})
}
