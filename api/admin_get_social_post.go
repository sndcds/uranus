package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/model"
)

// TODO: Docs

func (h *ApiHandler) AdminGetSocialPost(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-social-post")
	ctx := gc.Request.Context()
	postUuid, ok := socialPostUuid(gc, apiRequest)
	if !ok {
		return
	}

	var result model.SocialPost
	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		if _, txErr := h.socialPostPermission(gc, tx, postUuid); txErr != nil {
			return txErr
		}
		var err error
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
	apiRequest.Success(http.StatusOK, result)
}
