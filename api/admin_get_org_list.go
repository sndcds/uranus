package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// AdminGetOrgList() Retrieves the list of organizations accessible to the
// authenticated user, including organization details, upcoming event counts,
// venue and space counts, logos, and the user's permissions for each
// organization.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires an authenticated user.
//   - Organization visibility and access filtering are handled by SqlAdminGetOrgList
//     using the authenticated user's UUID.
//   - Organization permissions are used to determine whether the user can edit the
//     organization, delete it, or manage its team.

// TODO:
//   - Check rows.Err() after iterating over the query results.

func (h *ApiHandler) AdminGetOrgList(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org-list")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	rows, err := h.DbPool.Query(ctx, app.UranusInstance.SqlAdminGetOrgList, userUuid)
	if err != nil {
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	type Response struct {
		Organizations     []model.OrgListItem `json:"organizations"`
		OrganizationCount int32               `json:"organization_count"`
	}

	result := Response{
		Organizations: []model.OrgListItem{},
	}

	for rows.Next() {
		var org model.OrgListItem
		var userPermissions app.Permissions
		var logoUuid *string
		var lightThemeLogoUuid *string
		var darkThemeLogoUuid *string

		err := rows.Scan(
			&org.Uuid,
			&org.Name,
			&org.City,
			&org.Country,
			&org.TotalUpcomingEvents,
			&org.VenueCount,
			&org.SpaceCount,
			&userPermissions,
			&logoUuid,
			&lightThemeLogoUuid,
			&darkThemeLogoUuid,
		)

		if err != nil {
			debugf(err.Error())
			apiRequest.InternalServerError()
			return
		}

		if logoUuid != nil {
			url := ImageUrl(*logoUuid)
			org.LogoUrl = &url
		}

		if lightThemeLogoUuid != nil {
			url := ImageUrl(*lightThemeLogoUuid)
			org.LightThemeLogoUrl = &url
		}

		if darkThemeLogoUuid != nil {
			url := ImageUrl(*darkThemeLogoUuid)
			org.DarkThemeLogoUrl = &url
		}

		org.CanEditOrg = userPermissions.Has(app.UserPermEditOrg)
		org.CanDeleteOrg = userPermissions.Has(app.UserPermDeleteOrg)
		org.CanManageTeam = userPermissions.Has(app.UserPermManageTeam)

		result.Organizations = append(result.Organizations, org)
	}

	err = rows.Err()
	if err != nil {
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}

	result.OrganizationCount = int32(len(result.Organizations))

	apiRequest.Success(http.StatusOK, result)
}
