package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Deletes the specified organization and all associated data, including
// venues, spaces, events and other organization-related records, through PostgreSQL
// cascading deletes, after verifying the user's password.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires the authenticated user to re-enter their password.
//   - Requires UserPermDeleteOrg for the specified organization.

// TODO:
//	 - Implement validation by email for extended security. System should send an
//     email to the user with a number code. ....

func (h *ApiHandler) AdminDeleteOrg(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-delete-org")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	err := h.VerifyUserPassword(gc, userUuid)
	if err != nil {
		apiRequest.Error(http.StatusUnauthorized, err.Error())
		return
	}

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("org_uuid", orgUuid)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		// Check organization permissions
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, orgUuid, app.UserPermDeleteOrg,
		)
		if txErr != nil {
			return txErr
		}

		query := fmt.Sprintf(
			`DELETE FROM %s.organization WHERE uuid = $1::uuid`,
			h.DbSchema,
		)

		cmdTag, err := tx.Exec(ctx, query, orgUuid)
		if err != nil {
			return TxInternalError(err)
		}

		if cmdTag.RowsAffected() == 0 {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  fmt.Errorf("organization not found"),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Message)
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "organization deleted successfully")
}
