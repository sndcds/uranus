package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// GetPortalGeoJSON returns the geographic data of a portal as a GeoJSON object.
//
// Purpose:
//   - Requires a portal UUID as a request parameter.
//   - Optionally filters the geographic data by a portal geometry UUID.
//   - Returns the portal's geographic features as GeoJSON.
//   - Includes the configured API URL as response metadata.
//   - Returns Not Found if the portal does not exist.
//
// Status: Active
// Tested: Vrified
func (h *ApiHandler) GetPortalGeoJSON(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-portal-geojson")
	ctx := gc.Request.Context()

	portalUuid, ok := apiRequest.RequiredParam(gc, "portalIdentifier")
	if !ok {
		return
	}
	if !app.ValidUuid(portalUuid) {
		apiRequest.Error(http.StatusBadRequest, "parameter portalIdentifier must be a valid UUID")
		return
	}

	portalGeometryUuid := gc.Query("geometry")
	if portalGeometryUuid != "" {
		apiRequest.SetMeta("geometry", portalGeometryUuid)
	}

	var geojson map[string]interface{}

	var geometryParam any
	if portalGeometryUuid != "" {
		geometryParam = portalGeometryUuid
	}

	err := h.DbPool.QueryRow(
		ctx,
		app.UranusInstance.SqlGetPortalGeoJSON,
		portalUuid,
		geometryParam,
	).Scan(&geojson)

	if err != nil {
		if err == pgx.ErrNoRows {
			apiRequest.Error(http.StatusNotFound, "portal not found")
			return
		}

		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(http.StatusOK, geojson)
}
