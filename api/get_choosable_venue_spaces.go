package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// GetChoosableVenueSpaces returns the available spaces for a given venue.
//
// Purpose:
//   - Returns the list of selectable venue spaces.
//   - Filters spaces by venue.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableVenueSpaces(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-venue-spaces")
	ctx := gc.Request.Context()

	venueUuid, ok := apiRequest.RequiredParam(gc, "venueUuid")
	if !ok {
		return
	}

	apiRequest.SetMeta("venue_uuid", venueUuid)

	query := app.UranusInstance.SqlGetChoosableVenueSpaces
	rows, err := h.DbPool.Query(ctx, query, venueUuid)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	type Space struct {
		Uuid string  `json:"uuid"`
		Name *string `json:"name"`
	}

	spaces := make([]Space, 0)

	for rows.Next() {
		var space Space
		if err := rows.Scan(
			&space.Uuid,
			&space.Name,
		); err != nil {
			debugf(err.Error())
			apiRequest.InternalServerError()
			return
		}

		spaces = append(spaces, space)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.SetMeta("space_count", len(spaces))
	apiRequest.Success(http.StatusOK, spaces)
}
