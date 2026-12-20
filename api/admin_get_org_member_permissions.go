package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Retrieves the permission bitmask and display name of a specific member
// of the specified organization.
// Returns the member's user UUID, display name, and organization permissions.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires an authenticated user.
//   - Requires UserPermManagePermissions for the specified organization.
//   - Enforced by CheckOrgPermissionTx within the database transaction.
//   - Verifies that the requested member belongs to the specified organization.

func (h *ApiHandler) AdminGetOrgMemberPermissions(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org-member-permissions")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	memberUuid, ok := apiRequest.RequiredParam(gc, "memberUuid")
	if !ok {
		return
	}

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	var memberUserUuid string
	var memberUserDisplayName *string
	var permissions int64

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, orgUuid, app.UserPermManagePermissions)
		if txErr != nil {
			return txErr
		}

		userIdQuery := fmt.Sprintf(`
			SELECT oml.user_uuid, u.display_name
			FROM %s.organization_member_link oml
			JOIN %s.user u
				ON u.uuid = oml.user_uuid
			WHERE oml.org_uuid = $1::uuid
			    AND oml.user_uuid = $2::uuid
				AND oml.has_joined = TRUE`,
			h.DbSchema, h.DbSchema)
		err := tx.QueryRow(
			ctx, userIdQuery, orgUuid, memberUuid).Scan(
			&memberUserUuid, &memberUserDisplayName)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &ApiTxError{
					Code: http.StatusNotFound,
					Err: fmt.Errorf(
						"No member with uuid %s found in organization with uuid: %s",
						memberUuid, orgUuid),
				}
			}
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("Transaction failed: %s", err.Error()),
			}
		}

		query := fmt.Sprintf(`
			SELECT permissions
				FROM %s.organization_member_link
		   	WHERE user_uuid = $1::uuid
		   	    AND org_uuid = $2::uuid
				AND has_joined = TRUE`,
			h.DbSchema)

		err = tx.QueryRow(ctx, query, memberUserUuid, orgUuid).Scan(&permissions)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &ApiTxError{
					Code: http.StatusNotFound,
					Err: fmt.Errorf(
						"No permissions found for user with uuid: %s in organization with uuid: %s",
						memberUserUuid, orgUuid),
				}
			}
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("Transaction failed: %s", err.Error()),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, "")
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"user_uuid":         memberUserUuid,
			"user_display_name": memberUserDisplayName,
			"permissions":       permissions,
		})
}
