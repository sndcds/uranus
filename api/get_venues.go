package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/sql_utils"
)

type venueResponse struct {
	VenueUuid            string  `json:"uuid"`
	OrgUuid              string  `json:"org_uuid"`
	Type                 *string `json:"type"`
	TypeMarkerStyle      *string `json:"type_marker_style"`
	TypeName             *string `json:"type_name"`
	TypeDescription      *string `json:"type_description"`
	Name                 string  `json:"name"`
	Description          *string `json:"description"`
	Summary              *string `json:"summary"`
	ContactEmail         *string `json:"contact_email"`
	ContactPhone         *string `json:"contact_phone"`
	WebLink              *string `json:"web_link"`
	Street               *string `json:"street"`
	HouseNumber          *string `json:"house_number"`
	PostalCode           *string `json:"postal_code"`
	City                 *string `json:"city"`
	State                *string `json:"state"`
	Country              *string `json:"country"`
	Lat                  *string `json:"lat"`
	Lon                  *string `json:"lon"`
	OpenedAt             *string `json:"opened_at"`
	ClosedAt             *string `json:"closed_at"`
	TicketInfo           *string `json:"ticket_info"`
	TicketLink           *string `json:"ticket_link"`
	OpeningHours         *string `json:"opening_hours"`
	AccessibilityFlags   *int64  `json:"accessibility_flags"`
	AccessibilitySummary *string `json:"accessibility_summary"`
	ContentLanguage      *string `json:"content_language"`
	Slug                 *string `json:"slug"`
	Logos                *string `json:"logos"`
	Images               *string `json:"images"`
}

type venuesResponse struct {
	Venues     []venueResponse `json:"venues"`
	VenueCount int             `json:"venue_count"`
}

type venueFilters struct {
	Args          []interface{}
	ArgIndex      int
	ConditionsStr string
	LimitClause   string
}

// GetVenueTypeSummary returns aggregated venue counts grouped by venue type.
//
// Purpose:
//   - Returns the number of venues grouped by venue type.
//   - Applies the requested venue filters.
//   - Returns the aggregated summary as JSON.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetVenueTypeSummary(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-venue-type-summary")
	ctx := gc.Request.Context()

	filters, err := h.buildVenueFilters(gc, false)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	query := app.UranusInstance.SqlGetVenuesSummary
	query = strings.Replace(query, "{{conditions}}", filters.ConditionsStr, 1)

	_, err = json.MarshalIndent(filters, "", "  ")
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
	}

	var summary json.RawMessage
	err = h.DbPool.QueryRow(ctx, query, filters.Args...).Scan(&summary)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(http.StatusOK, summary)
}

// GetVenues returns a filtered and paginated list of venues.
//
// Purpose:
//   - Returns venues matching the requested filter parameters.
//   - Supports the venue filters and pagination configured by buildVenueFilters.
//   - Includes venue type information, contact details, address, and coordinates.
//   - Provides opening hours, ticket information, and accessibility details.
//   - Includes content language, slug, logos, and images.
//   - Returns the venues as a JSON array within the response.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetVenues(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-venues")
	ctx := gc.Request.Context()

	filters, err := h.buildVenueFilters(gc, true)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	query := app.UranusInstance.SqlGetVenues
	query = strings.Replace(query, "{{conditions}}", filters.ConditionsStr, 1)
	query = strings.Replace(query, "{{limit}}", filters.LimitClause, 1)

	rows, err := h.DbPool.Query(ctx, query, filters.Args...)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	venues := make([]venueResponse, 0)

	for rows.Next() {
		var v venueResponse

		err := rows.Scan(
			&v.VenueUuid,
			&v.OrgUuid,

			&v.Type,
			&v.TypeMarkerStyle,
			&v.TypeName,
			&v.TypeDescription,

			&v.Name,
			&v.Description,
			&v.Summary,

			&v.ContactEmail,
			&v.ContactPhone,
			&v.WebLink,

			&v.Street,
			&v.HouseNumber,
			&v.PostalCode,
			&v.City,
			&v.State,
			&v.Country,

			&v.Lat,
			&v.Lon,

			&v.OpenedAt,
			&v.ClosedAt,

			&v.TicketInfo,
			&v.TicketLink,
			&v.OpeningHours,

			&v.AccessibilityFlags,
			&v.AccessibilitySummary,

			&v.ContentLanguage,
			&v.Slug,

			&v.Logos,
			&v.Images,
		)

		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}

		venues = append(venues, v)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	if limit, err := GetQueryInt64(gc, "limit"); err == nil && limit != nil {
		apiRequest.SetMeta("limit", *limit)
	}

	if offset, err := GetQueryInt64(gc, "offset"); err == nil && offset != nil {
		apiRequest.SetMeta("offset", *offset)
	}

	apiRequest.Success(
		http.StatusOK,
		venuesResponse{
			Venues:     venues,
			VenueCount: len(venues),
		},
	)
}

func (h *ApiHandler) buildVenueFilters(gc *gin.Context, useLang bool) (venueFilters, error) {
	allowed := map[string]struct{}{
		"lang":          {},
		"venues":        {},
		"organizations": {},
		"types":         {},
		"countries":     {},
		"states":        {},
		"cities":        {},
		"postal_code":   {},
		"name":          {},
		"search":        {},
		"accessibility": {},
		"lon":           {},
		"lat":           {},
		"radius":        {},
		"bbox":          {},
		"offset":        {},
		"limit":         {},
	}

	filters := venueFilters{}

	if err := validateAllowedQueryParams(gc, allowed); err != nil {
		return filters, err
	}

	filters.Args = []interface{}{}
	filters.ArgIndex = 1

	var conditions []string
	var errBuild error

	if useLang {
		langStr, _ := GetRequestParamWithDefault(gc, "lang", "de")
		if !app.ContainsString(h.Config.SupportedLanguages, langStr) {
			return filters, fmt.Errorf("unsupported language: %s", langStr)
		}

		filters.Args = append(filters.Args, langStr)
		filters.ArgIndex++
	}

	venueUuidsStr, _ := GetRequestParam(gc, "venue_uuids")
	orgUuidsStr, _ := GetRequestParam(gc, "org_uuids")
	typesStr, _ := GetRequestParam(gc, "types")
	countriesStr, _ := GetRequestParam(gc, "countries")
	citiesStr, _ := GetRequestParam(gc, "cities")
	postalCodeStr, _ := GetRequestParam(gc, "postal_code")
	nameStr, _ := GetRequestParam(gc, "name")
	// searchStr, _ := GetRequestParam(gc, "search") TODO: !
	accessibilityStr, _ := GetRequestParam(gc, "accessibility")
	lon, hasLon := GetRequestFloat64(gc, "lon")
	lat, hasLat := GetRequestFloat64(gc, "lat")
	radius, hasRadius := GetRequestFloat64(gc, "radius")

	// Bounding box

	bbox, hasBBox, err := GetRequestBBox(gc, "bbox")
	if err != nil {
		return filters, err
	}

	if hasBBox {
		filters.ArgIndex, errBuild = sql_utils.BuildGeoBBoxCondition(
			&bbox,
			"v.point",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	// Uuid filters

	if venueUuidsStr != "" {
		venueUuids := strings.Split(venueUuidsStr, ",")
		filters.ArgIndex, errBuild = sql_utils.BuildColumnInUuidCondition(
			venueUuids,
			"v.uuid",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if orgUuidsStr != "" {
		orgUuids := strings.Split(orgUuidsStr, ",")
		filters.ArgIndex, errBuild = sql_utils.BuildColumnInUuidCondition(
			orgUuids,
			"v.org_uuid",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	// Text filters

	if nameStr != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildSanitizedIlikeConditions(
			nameStr,
			"v.name",
			"name",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	/* TODO: Change search implementation!
	if searchStr != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildSanitizedSearchCondition(
			searchStr,
			"v.search_text",
			"search",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}
	*/

	if citiesStr != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildSanitizedIlikeConditions(
			citiesStr,
			"v.city",
			"cities",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if postalCodeStr != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildLikeConditions(
			postalCodeStr,
			"v.postal_code",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	// IN filters

	if typesStr != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildInConditionForStringSlice(
			typesStr,
			"v.type = ANY($%d::text[])",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if countriesStr != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildInConditionForStringSlice(
			countriesStr,
			"v.country = ANY($%d::text[])",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	// Accessibility

	if accessibilityStr != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildBitmaskCondition(
			accessibilityStr,
			"v.accessibility_flags",
			"accessibility",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	// Radius

	if hasLon && hasLat && hasRadius {
		filters.ArgIndex, errBuild = sql_utils.BuildGeoRadiusCondition(
			lon,
			lat,
			radius,
			"v.point",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	// WHERE

	if len(conditions) > 0 {
		filters.ConditionsStr = " AND " + strings.Join(conditions, " AND ")
	}

	// Limit and Offset

	offset, err := GetQueryInt64(gc, "offset")
	if err != nil {
		return filters, err
	}

	limit, err := GetQueryInt64(gc, "limit")
	if err != nil {
		return filters, err
	}

	if limit != nil || offset != nil {
		filters.LimitClause, filters.ArgIndex, err = sql_utils.BuildLimitOffsetClause(
			limit,
			offset,
			filters.ArgIndex,
			&filters.Args,
		)
		if err != nil {
			return filters, err
		}
	}

	return filters, nil
}
