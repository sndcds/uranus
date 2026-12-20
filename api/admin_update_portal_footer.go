package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
)

// TODO: Docs

func (h *ApiHandler) AdminUpdatePortalFooter(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-portal-footer")
	ctx := gc.Request.Context()

	portalUuid, ok := apiRequest.RequiredParam(gc, "portalUuid")
	if !ok {
		return
	}

	// Parse JSON body
	var style map[string]any
	if err := gc.ShouldBindJSON(&style); err != nil {
		apiRequest.InvalidJSONInput()
		return
	}

	// Convert to JSON bytes
	styleJSON, err := json.Marshal(style)
	if err != nil {
		apiRequest.Error(http.StatusInternalServerError, "failed to marshal style JSON: "+err.Error())
		return
	}

	query := fmt.Sprintf(`UPDATE %s.portal SET footer = $1::jsonb WHERE uuid = $2::uuid`, h.DbSchema)
	_, err = h.DbPool.Exec(ctx, query, styleJSON, portalUuid)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "")
}
