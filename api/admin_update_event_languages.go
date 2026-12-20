package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
)

// TODO: Docs

func (h *ApiHandler) AdminUpdateEventLanguages(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-event-languages")
	ctx := gc.Request.Context()

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok { return }

	type eventLanguagesReq struct {
		Languages []string `json:"languages" binding:"required"`
	}

	var req eventLanguagesReq
	if err := gc.ShouldBindJSON(&req); err != nil {
		apiRequest.PayloadError()
		return
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		query := fmt.Sprintf(`UPDATE %s.event SET languages = $2 WHERE uuid = $1::uuid`, h.DbSchema)

		res, err := tx.Exec(ctx, query, eventUuid, req.Languages)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to update event: %v", err),
			}
		}

		rowsAffected := res.RowsAffected()
		if rowsAffected == 0 {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  errors.New("event not found"),
			}
		}

		err = RefreshEventProjections(ctx, tx, "event", []string{eventUuid})
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("refresh projection tables failed: %v", err),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.DatabaseError()
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "")
}
