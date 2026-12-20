package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// TODO: Docs

func (h *ApiHandler) AdminGetPermissionsList(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-permissions-list")
	ctx := gc.Request.Context()
	lang := gc.DefaultQuery("lang", "en")

	var permissionsJSON []byte

	err := h.DbPool.QueryRow(ctx, app.UranusInstance.SqlAdminGetPermissionList, lang).Scan(&permissionsJSON)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			apiRequest.Success(http.StatusOK, gin.H{})
			return
		}
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}

	var result any
	if err := json.Unmarshal(permissionsJSON, &result); err != nil {
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(http.StatusOK, result)
}
