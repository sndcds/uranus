package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Removes a member from the specified organization and deletes their

// associated organization permissions.
// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires the authenticated user to re-enter their password.
//   - Requires UserPermManageTeam for the specified organization.

func (h *ApiHandler) AdminDeleteOrgTeamMember(gc *gin.Context) {
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)
	apiRequest := api_utils.NewRequest(gc, "admin-delete-org-team-member")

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

	memberUuid, ok := apiRequest.RequiredParam(gc, "memberUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("member_uuid", memberUuid)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, orgUuid, app.UserPermManageTeam)
		if txErr != nil {
			return txErr
		}

		query := fmt.Sprintf(`
			DELETE FROM %s.organization_member_link
			WHERE org_uuid = $1::uuid
				AND user_uuid = $2::uuid`,
			h.DbSchema)

		result, err := tx.Exec(ctx, query, orgUuid, memberUuid)
		if err != nil {
			return TxInternalError(err)
		}

		if result.RowsAffected() == 0 {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  fmt.Errorf("organization team member not found"),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SuccessNoData(
		http.StatusOK,
		"organization team member deleted successfully",
	)
}
