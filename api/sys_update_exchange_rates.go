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

	var importedRates int
	var rateDate string

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		rates, err := exchange.UpdateExchangeRates(ctx, tx)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusBadGateway,
				Err:  fmt.Errorf("update exchange rates: %w", err),
			}
		}

		importedRates = len(rates)
		rateDate = rates[0].Date.Format("2006-01-02")

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.Success(http.StatusOK, gin.H{
		"imported_rates": importedRates,
		"rate_date":      rateDate,
	})
}
