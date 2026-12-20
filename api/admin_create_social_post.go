package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus-utils/uuid"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// Purpose: Creates a social media post for the specified organization,
// including its configured targets.

// Status: Not used yet
// Tested: Not verified
// Permission checks:
//   - Requires UserPermEditOrg for the specified organization.

func (h *ApiHandler) AdminCreateSocialPost(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-create-social-post")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	payload := decodeSocialPost(gc, apiRequest, true)
	if payload == nil {
		return
	}
	postUuid, err := uuid7_utils.Uuidv7String()
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	var result model.SocialPost
	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, *payload.OrgUuid.Value, app.UserPermEditOrg)
		if txErr != nil {
			return txErr
		}
		query := fmt.Sprintf(`
			INSERT INTO %s.social_post
			(uuid, org_uuid, source_type, source_uuid, created_by)
			VALUES ($1, $2, $3, $4, $5)`,
			h.DbSchema)

		_, err := tx.Exec(ctx, query, postUuid, payload.OrgUuid.Value, payload.SourceType.Value, payload.SourceUuid.Value, userUuid)
		if err != nil {
			return socialPostDBError(err)
		}
		if payload.Targets.Set {
			if txErr := h.updateSocialPostTargets(gc, tx, postUuid, *payload.OrgUuid.Value, *payload.Targets.Value); txErr != nil {
				return txErr
			}
		}
		result, err = scanSocialPost(tx.QueryRow(ctx, h.socialPostQuery()+" WHERE p.uuid = $1", postUuid))
		if err != nil {
			return socialPostDBError(err)
		}
		return nil
	})

	if txErr != nil {
		socialPostRespondError(apiRequest, txErr)
		return
	}

	apiRequest.Success(http.StatusCreated, result)
}
