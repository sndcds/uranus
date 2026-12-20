package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/sql_utils"
)

// GetChoosableVenues returns venues matching the requested search and location
// filters.
//
// Purpose:
//   - Supports case-insensitive partial matching by venue name.
//   - Optionally filters venues by geographic radius when latitude, longitude,
//     and radius are provided.
//   - Returns venue UUID, scope, name, city, state, and country.
//   - Orders results alphabetically by venue name.
//   - Includes the number of returned venues as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableVenues(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-venues")
	ctx := gc.Request.Context()

	nameStr, _ := GetRequestParam(gc, "name")
	lat, hasLat := GetRequestFloat64(gc, "lat")
	lon, hasLon := GetRequestFloat64(gc, "lon")
	radius, hasRadius := GetRequestFloat64(gc, "radius")

	var conditions []string
	args := []interface{}{}
	argIndex := 1

	argIndex, errBuild := sql_utils.BuildSanitizedIlikeConditions(
		nameStr, "name", "name", argIndex, &conditions, &args)
	if errBuild != nil {
		apiRequest.InternalServerError()
		return
	}

	if hasLat && hasLon && hasRadius {
		argIndex, errBuild = sql_utils.BuildGeoRadiusCondition(
			lon, lat, radius, "point", argIndex, &conditions, &args)
		if errBuild != nil {
			apiRequest.InternalServerError()
			return
		}
	}

	query := fmt.Sprintf(`
		SELECT uuid, scope, name, city, state, country
		FROM %s.venue`,
		h.DbSchema)
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY LOWER(name) ASC"

	rows, err := h.DbPool.Query(ctx, query, args...)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type Venue struct {
		Uuid    string  `json:"uuid"`
		Scope   string  `json:"scope"`
		Name    *string `json:"name"`
		City    *string `json:"city,omitempty"`
		State   *string `json:"state,omitempty"`
		Country *string `json:"country,omitempty"`
	}

	var venues []Venue

	for rows.Next() {
		var venue Venue
		err := rows.Scan(
			&venue.Uuid,
			&venue.Scope,
			&venue.Name,
			&venue.City,
			&venue.State,
			&venue.Country,
		)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}
		venues = append(venues, venue)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	apiRequest.SetMeta("venue_count", len(venues))
	apiRequest.Success(http.StatusOK, venues)
}
