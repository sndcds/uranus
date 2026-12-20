package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// GetChoosableOrgVenues returns the available venues for an organization.
//
// Purpose:
//   - Returns the list of selectable venues.
//   - Filters venues by organization.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableOrgVenues(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-org-venues")
	ctx := gc.Request.Context()

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	query := app.UranusInstance.SqlGetChoosableOrgVenues
	rows, err := h.DbPool.Query(ctx, query, orgUuid)
	if err != nil {
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	venues := make([]model.ChoosableVenueInfo, 0)

	for rows.Next() {
		var venue model.ChoosableVenueInfo
		err := rows.Scan(
			&venue.Uuid,
			&venue.Name,
			&venue.City,
			&venue.Country,
		)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}

		venues = append(venues, venue)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.SetMeta("venues_count", len(venues))
	apiRequest.Success(http.StatusOK, venues)
}
