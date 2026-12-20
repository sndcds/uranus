package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/sql_utils"
)

// GetChoosableOrgs returns organizations matching the requested search and
// location filters.
//
// Purpose:
//   - Supports case-insensitive partial matching by organization name.
//   - Optionally filters organizations by geographic radius when latitude,
//     longitude, and radius are provided.
//   - Returns organization UUID, name, city, state, and country.
//   - Orders results alphabetically by organization name.
//   - Includes the number of returned organizations as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableOrgs(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-orgs")
	ctx := gc.Request.Context()

	nameStr, _ := GetRequestParam(gc, "name")
	lat, hasLat := GetRequestFloat64(gc, "lat")
	lon, hasLon := GetRequestFloat64(gc, "lon")
	radius, hasRadius := GetRequestFloat64(gc, "radius")

	var conditions []string
	args := []interface{}{}
	argIndex := 1

	argIndex, errBuild := sql_utils.BuildSanitizedIlikeConditions(nameStr, "name", "name", argIndex, &conditions, &args)
	if errBuild != nil {
		apiRequest.InternalServerError()
		return
	}

	if hasLat && hasLon && hasRadius {
		argIndex, errBuild = sql_utils.BuildGeoRadiusCondition(lon, lat, radius, "point", argIndex, &conditions, &args)
		if errBuild != nil {
			apiRequest.InternalServerError()
			return
		}
	}

	query := fmt.Sprintf("SELECT uuid, name, city, state, country FROM %s.organization", h.DbSchema)
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY LOWER(name) ASC"

	rows, err := h.DbPool.Query(ctx, query, args...)
	if err != nil {
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type Org struct {
		Uuid    string  `json:"uuid"`
		Name    *string `json:"name"`
		City    *string `json:"city,omitempty"`
		State   *string `json:"state,omitempty"`
		Country *string `json:"country,omitempty"`
	}

	var orgs []Org

	for rows.Next() {
		var org Org
		if err := rows.Scan(
			&org.Uuid,
			&org.Name,
			&org.City,
			&org.State,
			&org.Country,
		); err != nil {
			apiRequest.DatabaseError()
			return
		}
		orgs = append(orgs, org)
	}

	if err := rows.Err(); err != nil {
		apiRequest.DatabaseError()
		return
	}

	apiRequest.SetMeta("organization_count", len(orgs))
	apiRequest.Success(http.StatusOK, orgs)
}
