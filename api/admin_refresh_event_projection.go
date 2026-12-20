package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
)

// TODO: Docs

func (h *ApiHandler) AdminRefreshEventProjections(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-refresh-event-projection")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	code := gc.Query("code")
	debugf("code %s", code)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {

		// Optional: authorization check
		_ = userUuid
		err := RefreshEventProjections(
			ctx,
			tx,
			"event",
			[]string{eventUuid},
		)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  err,
			}
		}
		return nil
	})
	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "projection refreshed")
}
