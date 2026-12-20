package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Deletes the specified venue and its associated data through PostgreSQL
// cascading deletes, if configured, after verifying the user's password and
// organization permissions.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires the authenticated user to re-enter their password.
//   - Requires UserPermDeleteVenue for the organization associated with the venue.

func (h *ApiHandler) AdminDeleteVenue(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-delete-venue")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	err := h.VerifyUserPassword(gc, userUuid)
	if err != nil {
		apiRequest.Error(http.StatusUnauthorized, err.Error())
		return
	}

	venueUuid, ok := apiRequest.RequiredParam(gc, "venueUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("venue_uuid", venueUuid)

	venueFound := false

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		// Retrieve the organization associated with the venue.
		var orgUuid string

		query := fmt.Sprintf(
			`SELECT org_uuid FROM %s.venue WHERE uuid = $1::uuid`,
			h.DbSchema,
		)

		err := tx.QueryRow(ctx, query, venueUuid).Scan(&orgUuid)
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil
			}
			return TxInternalError(err)
		}

		venueFound = true

		// Verify that the user has permission to delete venues in this organization.
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, orgUuid, app.UserPermDeleteVenue)
		if txErr != nil {
			return txErr
		}

		// Delete the venue.
		query = fmt.Sprintf(
			`DELETE FROM %s.venue WHERE uuid = $1::uuid`,
			h.DbSchema,
		)

		cmdTag, err := tx.Exec(ctx, query, venueUuid)
		if err != nil {
			return TxInternalError(err)
		}

		if cmdTag.RowsAffected() == 0 {
			venueFound = false
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Message)
		return
	}

	if !venueFound {
		apiRequest.Error(http.StatusNotFound, "venue not found")
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "venue deleted successfully")
}
