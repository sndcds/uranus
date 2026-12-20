package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// Purpose: Retrieves the specified portal and its configuration.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires the user to be authenticated.
//   - Enforced in SQL for the specified portal; no additional checks needed in Go.

func (h *ApiHandler) AdminGetPortal(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-portal")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	portalUuid, ok := apiRequest.RequiredParam(gc, "portalUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("portal_uuid", portalUuid)

	query := app.UranusInstance.SqlAdminGetPortal
	row := h.DbPool.QueryRow(ctx, query, portalUuid, userUuid)

	var portal model.Portal
	portal.Uuid = portalUuid
	err := row.Scan(
		&portal.OrgUuid,
		&portal.Slug,
		&portal.Name,
		&portal.Description,
		&portal.Filter,
		&portal.Config,
		&portal.GeometryUuid,
		&portal.GeographicFilter,
		&portal.OrgFilter)

	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{"portal": portal},
		"portal loaded successfully")
}
