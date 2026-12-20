package api

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sndcds/uranus/app"

	api_utils "github.com/sndcds/uranus-utils/api"

	"github.com/sndcds/uranus/exchange"
)

// ExchangeConvert converts an amount between two currencies using the
// latest available ECB exchange rates. Amount defaults to 1.
func (h *ApiHandler) ExchangeConvert(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "exchange-convert")
	ctx := gc.Request.Context()

	srcCurrency := strings.ToUpper(strings.TrimSpace(gc.Query("src_currency")))
	dstCurrency := strings.ToUpper(strings.TrimSpace(gc.Query("dst_currency")))

	amount := 1.0

	if value := gc.Query("amount"); value != "" {
		parsedAmount, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(parsedAmount) || math.IsInf(parsedAmount, 0) || parsedAmount < 0 {
			apiRequest.Error(http.StatusBadRequest, "amount must be a non-negative number")
			return
		}
		amount = parsedAmount
	}

	if srcCurrency == "" || dstCurrency == "" {
		apiRequest.Error(http.StatusBadRequest, "src_currency and dst_currency are required")
		return
	}

	if len(srcCurrency) != 3 || len(dstCurrency) != 3 {
		apiRequest.Error(http.StatusBadRequest, "currencies must be three-letter currency codes")
		return
	}

	var data struct {
		Amount          float64 `json:"amount"`
		SrcCurrency     string  `json:"src_currency"`
		DstCurrency     string  `json:"dst_currency"`
		SrcRate         float64 `json:"src_rate"`
		DstRate         float64 `json:"dst_rate"`
		ExchangedAmount float64 `json:"exchanged_amount"`
		RateDate        string  `json:"rate_date"`
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		lookupDate := time.Now().UTC()

		// ECB rates are expressed relative to EUR.
		// EUR therefore always has a rate of 1.
		getRate := func(currency string) (float64, time.Time, *ApiTxError) {
			rate, err := exchange.GetExchangeRate(
				ctx,
				tx,
				currency,
				lookupDate,
			)
			if err != nil {
				return 0, time.Time{}, &ApiTxError{
					Code: http.StatusInternalServerError,
					Err: fmt.Errorf(
						"get exchange rate for %s: %w",
						currency,
						err,
					),
				}
			}

			if rate.Rate <= 0 {
				return 0, time.Time{}, &ApiTxError{
					Code: http.StatusInternalServerError,
					Err: fmt.Errorf(
						"invalid exchange rate for %s",
						currency,
					),
				}
			}

			return rate.Rate, rate.Date, nil
		}

		srcRate, srcDate, err := getRate(srcCurrency)
		if err != nil {
			return err
		}

		dstRate, dstDate, err := getRate(dstCurrency)
		if err != nil {
			return err
		}

		app.Debugf("srcDate: %v", srcDate)
		app.Debugf("dstDate: %v", dstDate)

		// Both rates must refer to the same ECB publication date.
		if !srcDate.Equal(dstDate) {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err: fmt.Errorf(
					"exchange rates have different dates: %s and %s",
					srcDate.Format("2006-01-02"),
					dstDate.Format("2006-01-02"),
				),
			}
		}

		data.Amount = amount
		data.SrcCurrency = srcCurrency
		data.DstCurrency = dstCurrency
		data.SrcRate = srcRate
		data.DstRate = dstRate
		data.ExchangedAmount = amount / srcRate * dstRate
		data.RateDate = srcDate.Format("2006-01-02")

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.Success(http.StatusOK, data)
}
