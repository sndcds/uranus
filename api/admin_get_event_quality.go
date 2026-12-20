package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/service"
)

// Purpose: Retrieves and evaluates the quality of an event for administrative
// review. Checks the user's organization permissions and loads the event and
// its related data within a single database transaction.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires UserPermViewEventInsights or UserPermEditEvent for the event's
//     organization.
//   - Enforced by CheckOrgPermissionTx within the database transaction.

// TODO:
//   - Add language support.

func (h *ApiHandler) AdminGetEventQuality(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-event-quality")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	eventUuid := gc.Param("eventUuid")

	var id pgtype.UUID
	err := id.Scan(eventUuid)
	if err != nil || !id.Valid {
		apiRequest.Error(http.StatusBadRequest, "parameter eventUuid is invalid")
		return
	}

	var quality any

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		// Retrieve the organization associated with the event.
		orgUuid, err := h.GetOrgUuidByEventUuidTx(gc, tx, eventUuid)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &ApiTxError{
					Code: http.StatusNotFound,
					Err:  errors.New("event not found"),
				}
			}
			return TxInternalError(err)
		}

		// Check whether the user can view or edit events in this organization.
		permissionErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, orgUuid, app.UserPermViewEventInsights,
		)

		if permissionErr != nil {
			if permissionErr.Code != http.StatusForbidden {
				return permissionErr
			}

			permissionErr = h.CheckOrgPermissionTx(
				gc, tx, userUuid, orgUuid, app.UserPermEditEvent,
			)

			if permissionErr != nil {
				return permissionErr
			}
		}

		// Load the event using the same transaction.
		event, err := h.loadAdminEventTx(ctx, tx, eventUuid, "de", userUuid)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &ApiTxError{
					Code: http.StatusNotFound,
					Err:  errors.New("event not found"),
				}
			}
			return TxInternalError(err)
		}

		quality = service.EvaluateEventQuality(event)

		return nil
	})

	if txErr != nil {
		debugf("%s, %v", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Message)
		return
	}

	apiRequest.SetMeta("lang", "de")
	apiRequest.Success(http.StatusOK, quality)
}
