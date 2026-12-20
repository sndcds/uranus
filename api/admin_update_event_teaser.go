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

type summaryRequest struct {
	Summary string `json:"summary" binding:"required"`
}

func (h *ApiHandler) AdminUpdateEventSummary(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-event-summary")
	ctx := gc.Request.Context()

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	var req summaryRequest
	if err := gc.ShouldBindJSON(&req); err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		query := fmt.Sprintf(`UPDATE %s.event SET summary = $2 WHERE id = $1`, h.DbSchema)

		res, err := tx.Exec(ctx, query, eventUuid, req.Summary)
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
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SetMeta("event_uuid", eventUuid)
	apiRequest.SuccessNoData(http.StatusOK, "event summary updated successfully")
}
