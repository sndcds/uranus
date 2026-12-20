package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// GetPortalGeometrySelect returns the available geometry selection options for a portal.
//
// Purpose:
//   - Resolves the portal UUID from the request.
//   - Optionally filters geometry options by group ID.
//   - Returns geometry names, ordering, group, type, administrative level, and UUID.
//   - Excludes entries without a valid geometry UUID.
//   - Includes the number of returned geometry options as response metadata.
//   - Returns Not Found if the portal does not exist.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetPortalGeometrySelect(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-portal-geometry-select")

	type PortalGeometrySelectItem struct {
		Name         string  `json:"name"`
		Order        int     `json:"order"`
		GroupId      *int    `json:"group_id"`
		Type         *string `json:"type"`
		AdminLevel   *int    `json:"admin_level"`
		GeometryUuid string  `json:"geometry_uuid"`
	}

	portalUuid, ok := apiRequest.RequiredParam(gc, "portalIdentifier")
	if !ok {
		return
	}

	if !app.ValidUuid(portalUuid) {
		apiRequest.Error(http.StatusBadRequest, "parameter portalIdentifier is invalid")
		return
	}

	apiRequest.SetMeta("portal_uuid", portalUuid)

	var groupId *int
	query := gc.Request.URL.Query()
	if query.Has("group") {
		value, err := strconv.ParseInt(query.Get("group"), 10, 32)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.Error(http.StatusBadRequest, "group must be a valid integer")
			return
		}
		group := int(value)
		groupId = &group
	}

	rows, err := h.DbPool.Query(
		gc.Request.Context(),
		app.UranusInstance.SqlGetPortalGeometrySelect,
		portalUuid,
		groupId)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	portalExists := false
	items := make([]PortalGeometrySelectItem, 0)
	for rows.Next() {
		portalExists = true
		var name, geometryUuid *string
		var item PortalGeometrySelectItem
		err := rows.Scan(
			&name,
			&item.Order,
			&item.GroupId,
			&item.Type,
			&item.AdminLevel,
			&geometryUuid)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}
		if geometryUuid != nil {
			item.Name = *name
			item.GeometryUuid = *geometryUuid
			items = append(items, item)
		}
	}
	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	if !portalExists {
		apiRequest.NotFound("portal not found")
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"portal_geometry_select": items,
			"portal_geometry_count":  len(items),
		},
	)
}
