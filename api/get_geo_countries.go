package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// GetGeoCountries returns the available geographic country data.
//
// Purpose:
//   - Retrieves country data using the configured geographic country query.
//   - Includes all non-null fields returned by the database.
//   - Returns the countries as a JSON array of objects.
//   - Returns an empty array when no countries are available.
//
// Status: Active
// Tested: Not verified
func (h *ApiHandler) GetGeoCountries(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-geo-countries")
	ctx := gc.Request.Context()

	rows, err := h.DbPool.Query(
		ctx,
		app.UranusInstance.SqlGetGeoCountries,
	)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	fieldDescriptions := rows.FieldDescriptions()

	countries := make([]map[string]interface{}, 0)

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}

		country := make(
			map[string]interface{},
			len(values),
		)

		for i, fd := range fieldDescriptions {
			if values[i] != nil {
				country[string(fd.Name)] = values[i]
			}
		}

		countries = append(
			countries,
			country,
		)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"country_count": len(countries),
			"countries":     countries,
		},
	)
}

// GetGeoCountryStates returns the available geographic states or regions of a
// country.
//
// Purpose:
//   - Requires a country slug as a request parameter.
//   - Retrieves the geographic states or regions associated with the specified
//     country.
//   - Includes all non-null fields returned by the database.
//   - Returns the country slug as response metadata.
//   - Returns the states as a JSON array of objects.
//   - Returns an empty array when no states are available.
//
// Status: Active
// Tested: Not verified
func (h *ApiHandler) GetGeoCountryStates(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-geo-country-states")
	ctx := gc.Request.Context()

	countrySlug, ok := apiRequest.RequiredParam(gc, "countrySlug")
	if !ok {
		return
	}

	query := app.UranusInstance.SqlGetGeoCountryStates

	rows, err := h.DbPool.Query(
		ctx,
		query,
		countrySlug,
	)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	fieldDescriptions := rows.FieldDescriptions()

	states := make([]map[string]interface{}, 0)

	for rows.Next() {
		values, err := rows.Values()

		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}

		state := make(
			map[string]interface{},
			len(values),
		)

		for i, fd := range fieldDescriptions {
			if values[i] != nil {
				state[string(fd.Name)] = values[i]
			}
		}

		states = append(
			states,
			state,
		)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"country": gin.H{
				"slug": countrySlug,
			},
			"state_count": len(states),
			"states":      states,
		},
	)
}

// GetGeoStateRegions returns the available geographic regions of a state within
// a country.
//
// Purpose:
//   - Requires a country slug and a state slug as request parameters.
//   - Retrieves the country and state names associated with the supplied slugs.
//   - Returns the country and state names as response metadata.
//   - Retrieves the geographic regions belonging to the specified country and
//     state.
//   - Includes all non-null fields returned by the database.
//   - Returns the regions as a JSON array of objects.
//   - Returns an empty array when no regions are available.
//
// Status: Active
// Tested: Not verified
func (h *ApiHandler) GetGeoStateRegions(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-geo-state-regions")
	ctx := gc.Request.Context()

	countrySlug, ok := apiRequest.RequiredParam(gc, "countrySlug")
	if !ok {
		return
	}

	stateSlug, ok := apiRequest.RequiredParam(gc, "stateSlug")
	if !ok {
		return
	}

	var countryName *string
	var stateName *string
	var regionName *string
	err := h.DbPool.QueryRow(
		ctx,
		app.UranusInstance.SqlGetGeoNamesBySlugs,
		countrySlug,
		stateSlug,
		"",
	).Scan(
		&countryName,
		&stateName,
		&regionName,
	)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	query := app.UranusInstance.SqlGetGeoStateRegions
	rows, err := h.DbPool.Query(ctx, query, countrySlug, stateSlug)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	defer rows.Close()

	fieldDescriptions := rows.FieldDescriptions()
	regions := make([]map[string]interface{}, 0)

	for rows.Next() {
		values, err := rows.Values()

		if err != nil {
			apiRequest.InternalServerError()
			return
		}

		region := make(map[string]interface{}, len(values))

		for i, fd := range fieldDescriptions {
			if values[i] != nil {
				region[string(fd.Name)] = values[i]
			}
		}

		regions = append(regions, region)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"country": gin.H{
				"slug": countrySlug,
				"name": countryName,
			},
			"state": gin.H{
				"slug": stateSlug,
				"name": stateName,
			},
			"region_count": len(regions),
			"regions":      regions,
		},
	)
}

// GetGeoRegion returns detailed geographic information about a region within a state and country.
//
// Purpose:
//   - Identifies the region using the country, state, and region slugs from the URL.
//   - Retrieves the country, state, and region codes, names, and slugs.
//   - Includes the region's geographic geometry as a GeoJSON value.
//   - Returns the country, state, and region as a structured JSON response.
//   - Returns Not Found if the requested geographic region does not exist.
//
// Status: Active
// Tested: Not verified
func (h *ApiHandler) GetGeoRegion(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-geo-region")
	ctx := gc.Request.Context()

	countrySlug := gc.Param("countrySlug")
	stateSlug := gc.Param("stateSlug")
	regionSlug := gc.Param("regionSlug")

	query := app.UranusInstance.SqlGetGeoRegion

	var (
		countryCode   string
		countryName   string
		countrySlugDB string
		stateCode     string
		stateName     string
		stateSlugDB   string
		regionCode    string
		regionName    string
		regionSlugDB  string
		geometry      string
	)

	err := h.DbPool.QueryRow(ctx, query, countrySlug, stateSlug, regionSlug).Scan(
		&countryCode,
		&countryName,
		&countrySlugDB,
		&stateCode,
		&stateName,
		&stateSlugDB,
		&regionCode,
		&regionName,
		&regionSlugDB,
		&geometry,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			apiRequest.NotFound("geo region not found")
			return
		}
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(http.StatusOK,
		gin.H{
			"country": gin.H{
				"code": countryCode,
				"name": countryName,
				"slug": countrySlugDB,
			},
			"state": gin.H{
				"code": stateCode,
				"name": stateName,
				"slug": stateSlugDB,
			},
			"region": gin.H{
				"code":     regionCode,
				"name":     regionName,
				"slug":     regionSlugDB,
				"geometry": json.RawMessage(geometry),
			},
		},
	)
}
