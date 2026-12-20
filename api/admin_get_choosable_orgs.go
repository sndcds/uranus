package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// AdminGetChoosableOrgs Returns the organizations available to the
// authenticated user.
// Including the permissions granted for each organization.
// Used to list all organizations the user has access to.
//
// Status: Active
// Tested: Verified
// Permission checks: Enforced by the SQL query.
//
// Ideas for new features:
//   - Eventually add filter options
//   - Eventually add limit and offset
func (h *ApiHandler) AdminGetChoosableOrgs(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-choosable-orgs")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	query := app.UranusInstance.SqlAdminChoosableOrgs
	rows, err := h.DbPool.Query(ctx, query, userUuid)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	var orgInfos []model.OrgInfo

	for rows.Next() {
		var orgInfo model.OrgInfo
		err := rows.Scan(
			&orgInfo.OrgUuid,
			&orgInfo.Name,
			&orgInfo.City,
			&orgInfo.Country,
			&orgInfo.Permissions)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}
		orgInfos = append(orgInfos, orgInfo)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	result := map[string]interface{}{
		"organizations":      orgInfos,
		"organization_count": len(orgInfos),
	}

	apiRequest.Success(http.StatusOK, result)
}
