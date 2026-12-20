package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// Purpose: Retrieves all favorite lists belonging to the specified organization
// that are accessible to the authenticated user.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires an authenticated user.
//   - User-specific access is applied by SqlAdminGetFavoriteLists.

func (h *ApiHandler) AdminGetFavoriteLists(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-favorite-lists")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("org_uuid", orgUuid)

	query := app.UranusInstance.SqlAdminGetFavoriteLists
	rows, err := h.DbPool.Query(ctx, query, orgUuid, userUuid)
	if err != nil {
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	var lists []model.FavoriteList

	for rows.Next() {
		var l model.FavoriteList

		if err := rows.Scan(
			&l.Uuid,
			&l.Name,
			&l.Description,
		); err != nil {
			debugf(err.Error())
			apiRequest.InternalServerError()
			return
		}

		lists = append(lists, l)
	}

	if err := rows.Err(); err != nil {
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(http.StatusOK, lists, "favorite lists loaded successfully")
}
