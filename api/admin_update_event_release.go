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

func (h *ApiHandler) AdminUpdateEventReleaseStatus(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-event-release-status")
	ctx := gc.Request.Context()

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	type Payload struct {
		ReleaseDate   *string `json:"release_date"`
		ReleaseStatus string  `json:"release_status" binding:"required"`
	}

	var req Payload
	if err := gc.ShouldBindJSON(&req); err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		query := fmt.Sprintf(`
			UPDATE %s.event SET release_status = $2, release_date = $3
			WHERE id = $1`,
			h.DbSchema)
		res, err := tx.Exec(ctx, query, eventUuid, req.ReleaseStatus, req.ReleaseDate)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to update event status: %v", err),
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
	apiRequest.SuccessNoData(http.StatusOK, "event release status updated successfully")
}
