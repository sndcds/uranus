package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Deletes a specific event date belonging to the specified event after
// verifying the user's password and organization permissions.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires the authenticated user to re-enter their password.
//   - Requires UserPermDeleteEvent for the organization associated with the event.

func (h *ApiHandler) AdminDeleteEventDate(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-delete-event-date")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	err := h.VerifyUserPassword(gc, userUuid)
	if err != nil {
		apiRequest.Error(http.StatusUnauthorized, err.Error())
		return
	}

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("event_uuid", eventUuid)

	eventDateUuid, ok := apiRequest.RequiredParam(gc, "dateUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("event_date_uuid", eventDateUuid)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		orgUuid, err := h.GetOrgUuidByEventUuidTx(gc, tx, eventUuid)
		if err != nil {
			return TxInternalError(err)
		}

		txErr := h.CheckOrgPermissionTx(gc, tx, userUuid, orgUuid, app.UserPermDeleteEvent)
		if txErr != nil {
			return txErr
		}

		query := fmt.Sprintf(`
			DELETE FROM %s.event_date
		   	WHERE uuid = $1::uuid
				AND event_uuid = $2::uuid`,
			h.DbSchema,
		)
		cmdTag, err := tx.Exec(ctx, query, eventDateUuid, eventUuid)
		if err != nil {
			return TxInternalError(err)
		}

		if cmdTag.RowsAffected() == 0 {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  fmt.Errorf("event date not found"),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Message)
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "event date deleted successfully")
}
