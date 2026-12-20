package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// TODO: Docs

func (h *ApiHandler) AdminGetSocialPublication(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-social-publication")
	if !app.ValidUuid(h.userUuid(gc)) {
		apiRequest.Error(http.StatusUnauthorized, "authentication required")
		return
	}
	publicationUuid, ok := socialPostUuid(gc, apiRequest)
	if !ok {
		return
	}
	ctx := gc.Request.Context()
	var result model.SocialPublication
	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		if txErr := h.socialPublicationPermission(gc, tx, publicationUuid); txErr != nil {
			return txErr
		}
		var err error
		result, err = scanSocialPublication(tx.QueryRow(ctx, h.socialPublicationQuery()+" WHERE p.uuid = $1", publicationUuid))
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
