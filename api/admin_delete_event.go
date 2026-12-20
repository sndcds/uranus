package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Deletes the specified event and all associated event dates through
// PostgreSQL cascading deletes, after verifying the user's password and
// organization permissions.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires the authenticated user to re-enter their password.
//   - Requires UserPermDeleteEvent for the organization associated with the event.

func (h *ApiHandler) AdminDeleteEvent(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-delete-event")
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

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		// Get the orgUuid first
		orgUuid, err := h.GetOrgUuidByEventUuidTx(gc, tx, eventUuid)
		if err != nil {
			return TxInternalError(err)
		}

		// Check if user has permissions to delete an event
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, orgUuid, app.UserPermDeleteEvent)
		if txErr != nil {
			return txErr
		}

		query := fmt.Sprintf(
			`DELETE FROM %s.event WHERE uuid = $1::uuid`,
			h.DbSchema,
		)

		cmdTag, err := tx.Exec(ctx, query, eventUuid)
		if err != nil {
			return TxInternalError(err)
		}

		if cmdTag.RowsAffected() == 0 {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  fmt.Errorf("event not found"),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Message)
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "event deleted successfully")
}
