package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
	"github.com/sndcds/uranus/sql_utils"
)

// eventType represents a type-genre mapping (example)
type eventType struct {
	TypeId  int `json:"type_id"`
	GenreId int `json:"genre_id"`
}

// eventResponse is the JSON structure for each event
type eventResponse struct {
	SearchRank              float32     `json:"search_rank"`
	Uuid                    string      `json:"uuid"`
	DateUuid                string      `json:"date_uuid"`
	DateSlug                string      `json:"date_slug"`
	Title                   string      `json:"title"`
	Subtitle                *string     `json:"subtitle,omitempty"`
	Summary                 *string     `json:"summary,omitempty"`
	StartDate               string      `json:"start_date"`
	StartTime               string      `json:"start_time,omitempty"`
	EndDate                 *string     `json:"end_date,omitempty"`
	EndTime                 *string     `json:"end_time,omitempty"`
	EntryTime               *string     `json:"entry_time,omitempty"`
	Duration                *int        `json:"duration,omitempty"`
	AllDay                  *bool       `json:"all_day,omitempty"`
	TicketLink              *string     `json:"ticket_link,omitempty"`
	SpaceUuid               *string     `json:"space_uuid,omitempty"`
	SpaceName               *string     `json:"space_name,omitempty"`
	SpaceAccessibilityFlags *string     `json:"space_accessibility_flags,omitempty"`
	VenueUuid               *string     `json:"venue_uuid,omitempty"`
	VenueName               *string     `json:"venue_name,omitempty"`
	VenueCity               *string     `json:"venue_city,omitempty"`
	VenueStreet             *string     `json:"venue_street,omitempty"`
	VenueHouse              *string     `json:"venue_house_number,omitempty"`
	VenuePostal             *string     `json:"venue_postal_code,omitempty"`
	VenueState              *string     `json:"venue_state,omitempty"`
	VenueCountry            *string     `json:"venue_country,omitempty"`
	VenueLat                *float64    `json:"venue_lat,omitempty"`
	VenueLon                *float64    `json:"venue_lon,omitempty"`
	ImageUuid               *string     `json:"image_uuid,omitempty"`
	ImagePath               *string     `json:"image_path,omitempty"`
	ImageAiLabel            *string     `json:"image_ai_label,omitempty"`
	OrgUuid                 string      `json:"org_uuid"`
	OrgName                 string      `json:"org_name"`
	OrgPostalCode           *string     `json:"org_postal_code,omitempty"`
	OrgCity                 *string     `json:"org_city,omitempty"`
	OrgCountry              *string     `json:"org_country,omitempty"`
	Categories              []int       `json:"categories,omitempty"`
	EventTypes              []eventType `json:"event_types,omitempty"`
	Languages               []string    `json:"languages,omitempty"`
	Tags                    []string    `json:"tags,omitempty"`
	MinAge                  *int        `json:"min_age,omitempty"`
	MaxAge                  *int        `json:"max_age,omitempty"`
	PriceType               *string     `json:"price_type,omitempty"`
	MinPrice                *float64    `json:"min_price,omitempty"`
	MaxPrice                *float64    `json:"max_price,omitempty"`
	Currency                *string     `json:"currency,omitempty"`

	VisitorInfoFlags *string `json:"visitor_info_flags,omitempty"`
	ReleaseStatus    *string `json:"release_status,omitempty"`

	PaginationSortAt string `json:"-"`
}

type eventsResponse struct {
	Events                  []eventResponse `json:"events"`
	EventCount              int             `json:"event_count"`
	LastEventDateUuid       *string         `json:"last_event_date_uuid"`
	LastEventStartAt        *string         `json:"last_event_start_at"`
	PaginationReferenceDate string          `json:"pagination_reference_date"`
}

type EventFilterMode uint8

const (
	EventFilterModeStandard EventFilterMode = iota
	EventFilterModeWeek
	EventFilterModeVenueSummary
	EventFilterModeGeoJSON
	EventFilterModeTypeSummary
	EventFilterModeList
)

type eventFilters struct {
	DateConditions    string
	ConditionsStr     string
	LimitClause       string
	SearchRankSelect  string
	PortalJoin        string
	PortalConditions  string
	OrderByConditions string
	Args              []interface{}
	ArgIndex          int
}

type summaryEntry struct {
	Id    int `json:"id"`
	Count int `json:"count"`
}

// GetEvents returns a filtered and paginated list of events.
//
// Purpose:
//   - Returns events matching the requested filter parameters.
//   - Supports search, date, category, location, and portal filters.
//   - Includes event, organization, venue, space, and visitor information.
//   - Provides pagination reference values for retrieving subsequent results.
//   - Generates date slugs and image paths for the returned events.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEvents(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-events")
	ctx := gc.Request.Context()

	params, err := getEventFilterParams(gc, []string{})
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	if params.Limit != nil {
		apiRequest.SetMeta("limit", *params.Limit)
	}

	if params.Offset != nil {
		apiRequest.SetMeta("offset", *params.Offset)
	}

	filters := eventFilters{}

	filters, err = h.buildEventFilters(params, true, EventFilterModeList)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	query := app.UranusInstance.SqlGetEventsProjected
	query = strings.Replace(query, "{{search_rank}}", filters.SearchRankSelect, 1)
	query = strings.Replace(query, "{{date_conditions}}", filters.DateConditions, 1)
	query = strings.Replace(query, "{{conditions}}", filters.ConditionsStr, 1)
	query = strings.Replace(query, "{{limit}}", filters.LimitClause, 1)
	query = strings.Replace(query, "{{portal_join}}", filters.PortalJoin, 1)
	query = strings.Replace(query, "{{portal_conditions}}", filters.PortalConditions, 1)
	query = strings.Replace(query, "{{order_by_conditions}}", filters.OrderByConditions, 1)

	/*
		debugf("query: %s", query)
		for i, a := range filters.Args {
			fmt.Printf("args[%d] = %#v\n", i, a)
		}
	*/

	rows, err := h.DbPool.Query(ctx, query, filters.Args...)
	if err != nil {
		debugf("Error scanning events: %v", err)
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	events := make([]eventResponse, 0)

	for rows.Next() {
		var e eventResponse
		var typesJSON []byte
		err := rows.Scan(
			&e.SearchRank,
			&e.DateUuid,
			&e.Uuid,
			&e.OrgUuid,
			&e.VenueUuid,
			&e.SpaceUuid,
			&e.StartDate,
			&e.StartTime,
			&e.EndDate,
			&e.EndTime,
			&e.EntryTime,
			&e.Duration,
			&e.AllDay,
			&e.ReleaseStatus,
			&e.TicketLink,
			&e.Title,
			&e.Subtitle,
			&e.Summary,
			&e.Categories,
			&typesJSON,
			&e.Languages,
			&e.Tags,
			&e.OrgName,
			&e.OrgPostalCode,
			&e.OrgCity,
			&e.OrgCountry,
			&e.ImageUuid,
			&e.ImageAiLabel,
			&e.VenueName,
			&e.VenueCity,
			&e.VenueStreet,
			&e.VenueHouse,
			&e.VenuePostal,
			&e.VenueState,
			&e.VenueCountry,
			&e.VenueLat,
			&e.VenueLon,
			&e.SpaceName,
			&e.SpaceAccessibilityFlags,
			&e.MinAge,
			&e.MaxAge,
			&e.PriceType,
			&e.MinPrice,
			&e.MaxPrice,
			&e.Currency,
			&e.VisitorInfoFlags,
			&e.PaginationSortAt,
		)
		if err != nil {
			debugf("Error scanning events: %v", err)
			apiRequest.InternalServerError()
			return
		}

		if e.StartTime == "" {
			// Dates without a time can be addressed by UUID instead of a slug.
			e.DateSlug = e.DateUuid
		} else {
			e.DateSlug = BuildDateSlug(e.StartDate, e.StartTime)
		}

		// Convert types JSON
		var rawTypes [][]int
		if len(typesJSON) > 0 {
			err := json.Unmarshal(typesJSON, &rawTypes)
			if err != nil {
				apiRequest.InternalServerError()
				return
			}
			e.EventTypes = make([]eventType, len(rawTypes))
			for i, pair := range rawTypes {
				e.EventTypes[i] = eventType{
					TypeId:  pair[0],
					GenreId: pair[1],
				}
			}
		} else {
			e.EventTypes = []eventType{}
		}

		if e.ImageUuid != nil {
			path := ImageUrl(*e.ImageUuid)
			e.ImagePath = &path
		}

		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		debugf("Error reading events: %v", err)
		apiRequest.InternalServerError()
		return
	}

	if len(events) == 0 {
		response := eventsResponse{
			Events:                  events,
			LastEventDateUuid:       nil,
			LastEventStartAt:        nil,
			PaginationReferenceDate: params.Start,
		}

		apiRequest.Success(http.StatusOK, response)
		return
	}

	lastEvent := events[len(events)-1]

	lastEventStartAt := lastEvent.PaginationSortAt
	lastEventDateUuid := lastEvent.DateUuid

	response := eventsResponse{
		Events:                  events,
		EventCount:              len(events),
		LastEventDateUuid:       &lastEventDateUuid,
		LastEventStartAt:        &lastEventStartAt,
		PaginationReferenceDate: params.Start,
	}

	apiRequest.Success(http.StatusOK, response)
}

// GetEventsWeek returns a filtered list of events grouped by calendar day for
// a given week.
//
// Purpose:
//   - Returns events for the seven-day period starting at the requested date.
//   - Applies the configured event and portal filters.
//   - Groups events by day and includes the number of additional events per day.
//   - Returns the week start and end dates.
//   - Guarantees a stable seven-day response for calendar views.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventsWeek(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-events-week")
	ctx := gc.Request.Context()

	params, err := getEventFilterParams(gc, []string{})
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	filters := eventFilters{}

	filters, err = h.buildEventFilters(params, true, EventFilterModeWeek)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	weekStart := params.Start
	if weekStart == "" {
		apiRequest.Error(http.StatusBadRequest, "start is required")
		return
	}

	weekEnd, err := computeWeekEnd(weekStart)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	query := app.UranusInstance.SqlGetEventsProjectedWeek

	query = strings.Replace(query, "{{week_start}}", weekStart, -1)
	query = strings.Replace(query, "{{week_end}}", weekEnd, -1)
	query = strings.Replace(query, "{{conditions}}", filters.ConditionsStr, 1)
	query = strings.Replace(query, "{{portal_join}}", filters.PortalJoin, 1)
	query = strings.Replace(query, "{{portal_conditions}}", filters.PortalConditions, 1)

	/*
		debugf("filters.ConditionsStr: %v", filters.ConditionsStr)
		debugf("filters.PortalJoin: %v", filters.PortalJoin)
		debugf("filters.PortalConditions: %v", filters.PortalConditions)
		debugf(query)
		debugf("ARGS (%d):\n", len(filters.Args))
		for i, arg := range filters.Args {
			debugf("ARGS[%d]: %#v", i, arg)
		}
	*/

	rows, err := h.DbPool.Query(ctx, query, filters.Args...)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	type calendarDayResponse struct {
		EventDay  string          `json:"event_day"`
		Events    json.RawMessage `json:"events"`
		MoreCount int             `json:"more_count"`
	}

	// Preallocate for 7 days (week view)
	days := make([]calendarDayResponse, 0, 7)

	for rows.Next() {
		var (
			day       string
			eventsRaw []byte
			moreCount int
		)

		// SAFE SCAN: only primitives + jsonb as []byte
		if err := rows.Scan(&day, &eventsRaw, &moreCount); err != nil {
			apiRequest.InternalServerError()
			return
		}

		// Normalize NULL JSON → empty array
		if len(eventsRaw) == 0 {
			eventsRaw = []byte("[]")
		}

		// Validate JSON (prevents corrupt upstream SQL)
		if !json.Valid(eventsRaw) {
			apiRequest.Error(http.StatusInternalServerError, "Invalid JSON")
			return
		}

		days = append(days, calendarDayResponse{
			EventDay:  day,
			Events:    json.RawMessage(eventsRaw),
			MoreCount: moreCount,
		})
	}

	if err := rows.Err(); err != nil {
		apiRequest.InternalServerError()
		return
	}

	// Guarantee stable 7-day output (important for UI calendars)
	response := struct {
		Days      []calendarDayResponse `json:"days"`
		WeekStart string                `json:"week_start"`
		WeekEnd   string                `json:"week_end"`
	}{
		Days:      days,
		WeekStart: weekStart,
		WeekEnd:   weekEnd,
	}

	apiRequest.Success(http.StatusOK, response)
}

// GetEventTypeSummary returns aggregated event counts by type and genre.
//
// Purpose:
//   - Returns the number of events grouped by event type.
//   - Returns the number of events grouped by event genre.
//   - Provides the total number of matching event dates.
//   - Applies the requested event filters and portal conditions.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventTypeSummary(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-events-type-summary")

	params, err := getEventFilterParams(gc, []string{
		"limit",
		"offset",
	})
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	filters := eventFilters{}

	filters, err = h.buildEventFilters(params, true, EventFilterModeStandard)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	typeSummary, err := h.loadSummary(gc.Request.Context(), filters, 0)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	genreSummary, err := h.loadSummary(gc.Request.Context(), filters, 1)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	totalQuery := fmt.Sprintf(`
	    SELECT COUNT(DISTINCT edp.event_date_uuid) AS total_count
	    FROM %s.event_date_projection edp
	    JOIN %s.event_projection ep ON ep.event_uuid = edp.event_uuid
	    {{portal_join}}
	    WHERE ep.release_status IN ('released', 'cancelled', 'deferred', 'rescheduled')
	    AND {{date_conditions}}
	    {{conditions}}
	    {{portal_conditions}}`,
		h.DbSchema,
		h.DbSchema,
	)

	totalQuery = strings.Replace(totalQuery, "{{date_conditions}}", filters.DateConditions, 1)
	totalQuery = strings.Replace(totalQuery, "{{conditions}}", filters.ConditionsStr, 1)
	totalQuery = strings.Replace(totalQuery, "{{portal_join}}", filters.PortalJoin, 1)
	totalQuery = strings.Replace(totalQuery, "{{portal_conditions}}", filters.PortalConditions, 1)

	var totalCount int64
	err = h.DbPool.QueryRow(gc.Request.Context(), totalQuery, filters.Args...).Scan(&totalCount)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"total_event_count": totalCount,
			"type_summary":      typeSummary,
			"genre_summary":     genreSummary,
		},
	)
}

// GetEventVenueSummary returns an aggregated event date count for each venue.
//
// Purpose:
//   - Returns venues matching the requested event filters.
//   - Groups event dates by venue.
//   - Includes each venue's UUID, name, and event date count.
//   - Sorts the results alphabetically by venue name.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventVenueSummary(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-events-venue-summary")

	ignoreList := []string{"limit", "offset"}

	params, err := getEventFilterParams(gc, ignoreList)

	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	filters := eventFilters{}

	filters, err = h.buildEventFilters(params, true, EventFilterModeVenueSummary)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	debugf("filters.DateConditions: %s", filters.DateConditions)
	debugf("filters.ConditionsStr: %s", filters.ConditionsStr)

	query := fmt.Sprintf(`
		SELECT jsonb_agg(
			jsonb_build_object(
				'venue_uuid', venue_uuid,
				'venue_name', venue_name,
				'date_count', date_count
			)
			ORDER BY venue_name ASC
		) AS venues
		FROM (
			SELECT
				COALESCE(edp.venue_uuid, ep.venue_uuid) AS venue_uuid,
				COALESCE(edp.venue_name, ep.venue_name) AS venue_name,
				COUNT(edp.event_date_uuid) AS date_count
			FROM %s.event_date_projection edp
			JOIN %s.event_projection ep
				ON ep.event_uuid = edp.event_uuid
			WHERE ep.release_status IN ('released', 'cancelled', 'deferred', 'rescheduled')
				AND {{date_conditions}}
				{{conditions}}
			GROUP BY
			    COALESCE(edp.venue_uuid, ep.venue_uuid),
				COALESCE(edp.venue_name, ep.venue_name)
		) AS venue_counts`,
		h.DbSchema, h.DbSchema)

	query = strings.ReplaceAll(query, "{{date_conditions}}", filters.DateConditions)
	query = strings.ReplaceAll(query, "{{conditions}}", filters.ConditionsStr)

	debugf(query)

	var jsonResult []byte

	err = h.DbPool.QueryRow(
		gc.Request.Context(),
		query,
		filters.Args...).Scan(
		&jsonResult)

	if err != nil {
		debugf(err.Error())
		apiRequest.Error(http.StatusInternalServerError, err.Error())
		return
	}

	var venues interface{}

	if err := json.Unmarshal(jsonResult, &venues); err != nil {
		apiRequest.Error(http.StatusInternalServerError, err.Error())
		return
	}

	apiRequest.Success(http.StatusOK, gin.H{"venue-summary": venues})
}

// GetEventsGeoJSON returns matching event venues as a GeoJSON FeatureCollection.
//
// Purpose:
//   - Returns venues matching the requested event filters.
//   - Represents each venue with valid coordinates as a GeoJSON Point feature.
//   - Includes venue UUID, name, city, country, and event count in feature properties.
//   - Provides venue and event counts as response metadata.
//   - Skips venues without valid coordinates.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventsGeoJSON(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-events-geojson")
	ctx := gc.Request.Context()

	params, err := getEventFilterParams(gc, []string{})
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	filters := eventFilters{}

	filters, err = h.buildEventFilters(params, true, EventFilterModeGeoJSON)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, "")
		return
	}

	query := app.UranusInstance.SqlGetEventsGeoJSON
	query = strings.Replace(query, "{{date_conditions}}", filters.DateConditions, 1)
	query = strings.Replace(query, "{{conditions}}", filters.ConditionsStr, 1)
	query = strings.Replace(query, "{{limit}}", filters.LimitClause, 1)
	query = strings.Replace(query, "{{portal_join}}", filters.PortalJoin, 1)
	query = strings.Replace(query, "{{portal_conditions}}", filters.PortalConditions, 1)

	/*
		debugf(query)
		debugf("ARGS (%d):\n", len(filters.Args))

		for i, arg := range filters.Args {
			fmt.Printf("  $%d = %#v (type %T)\n", i+1, arg, arg)
		}
	*/

	rows, err := h.DbPool.Query(ctx, query, filters.Args...)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	type GeoJSONGeometry struct {
		Type        string     `json:"type"`
		Coordinates [2]float64 `json:"coordinates"`
	}

	type GeoJSONFeature struct {
		Type       string                 `json:"type"`
		Geometry   GeoJSONGeometry        `json:"geometry"`
		Properties map[string]interface{} `json:"properties"`
	}

	type GeoJSONFeatureCollection struct {
		Type     string           `json:"type"`
		Features []GeoJSONFeature `json:"features"`
	}

	// Build features

	features := []GeoJSONFeature{}
	totalEvents := 0

	for rows.Next() {

		var venueUuid string
		var venueName string
		var venueCity *string
		var venueCountry *string
		var venueLon *float64
		var venueLat *float64
		var eventCount int

		if err := rows.Scan(
			&venueUuid,
			&venueName,
			&venueCity,
			&venueCountry,
			&venueLon,
			&venueLat,
			&eventCount,
		); err != nil {
			apiRequest.InternalServerError()
			return
		}

		totalEvents += eventCount

		// Skip invalid geometry
		if venueLon == nil || venueLat == nil {
			continue
		}

		feature := GeoJSONFeature{
			Type: "Feature",
			Geometry: GeoJSONGeometry{
				Type: "Point",
				Coordinates: [2]float64{
					*venueLon,
					*venueLat,
				},
			},
			Properties: map[string]interface{}{
				"uuid":        venueUuid,
				"name":        venueName,
				"city":        venueCity,
				"country":     venueCountry,
				"event_count": eventCount,
			},
		}

		features = append(features, feature)
	}

	if err := rows.Err(); err != nil {
		apiRequest.InternalServerError()
		return
	}

	if len(features) == 0 {
		apiRequest.SuccessNoData(http.StatusOK, "no events found")
		return
	}

	geojson := GeoJSONFeatureCollection{
		Type:     "FeatureCollection",
		Features: features,
	}

	// Response with Metadata
	apiRequest.SetMeta("venue_count", len(features))
	apiRequest.SetMeta("event_count", totalEvents)
	apiRequest.Success(http.StatusOK, geojson)
}

func validateAllowedQueryParams(c *gin.Context, allowed map[string]struct{}) error {
	for key := range c.Request.URL.Query() {
		if _, ok := allowed[key]; !ok {
			return fmt.Errorf("unsupported query parameter: %s", key)
		}
	}
	return nil
}

// Helper for nil strings
func derefString(s *string, fallback string) string {
	if s != nil && *s != "" {
		return *s
	}
	return fallback
}

func computeWeekEnd(weekStartStr string) (string, error) {
	const dateLayout = "2006-01-02"
	weekStart, err := time.Parse(dateLayout, weekStartStr)
	if err != nil {
		return "", err
	}
	weekEnd := weekStart.AddDate(0, 0, 6)
	return weekEnd.Format(dateLayout), nil
}

func (h *ApiHandler) loadSummary(
	ctx context.Context,
	filters eventFilters,
	jsonIndex int,
) ([]summaryEntry, error) {

	query := fmt.Sprintf(`
		SELECT id, COUNT(*) AS date_count
		FROM (
			SELECT
				edp.event_date_uuid,
				(elem->>%d)::int AS id
			FROM %s.event_date_projection edp
			JOIN %s.event_projection ep
				ON ep.event_uuid = edp.event_uuid
			CROSS JOIN LATERAL jsonb_array_elements(ep.types) AS elem
			{{portal_join}}
			WHERE ep.release_status IN ('released', 'cancelled', 'deferred', 'rescheduled')
			AND {{date_conditions}}
			{{conditions}}
			{{portal_conditions}}
			GROUP BY
				edp.event_date_uuid,
				(elem->>%d)::int
		) grouped
		GROUP BY id
		ORDER BY date_count DESC`,
		jsonIndex,
		h.DbSchema,
		h.DbSchema,
		jsonIndex,
	)

	query = strings.Replace(query, "{{date_conditions}}", filters.DateConditions, 1)
	query = strings.Replace(query, "{{conditions}}", filters.ConditionsStr, 1)
	query = strings.Replace(query, "{{portal_join}}", filters.PortalJoin, 1)
	query = strings.Replace(query, "{{portal_conditions}}", filters.PortalConditions, 1)

	rows, err := h.DbPool.Query(ctx, query, filters.Args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summary := make([]summaryEntry, 0)

	for rows.Next() {
		var s summaryEntry
		if err := rows.Scan(&s.Id, &s.Count); err != nil {
			return nil, err
		}
		summary = append(summary, s)
	}

	return summary, rows.Err()
}

func buildSearchFilter(
	searchStr string,
	argIndex int,
	args *[]interface{},
	conditions *[]string,
) (searchRankSelect string, newArgIndex int) {

	if searchStr == "" {
		return "", argIndex
	}

	*args = append(*args, searchStr)

	searchParam := argIndex
	argIndex++

	rankExpression := fmt.Sprintf(`
        uranus.event_search_rank(
            ep.search_vector,
            edp.search_vector,
            ep.title,
            ep.subtitle,
            COALESCE(edp.venue_name, ep.venue_name),
            $%d
        )
    `, searchParam)

	*conditions = append(
		*conditions,
		fmt.Sprintf(
			"%s > 0.4",
			rankExpression,
		),
	)

	return fmt.Sprintf("%s AS search_rank", rankExpression), argIndex
}

func getEventFilterParams(
	gc *gin.Context,
	ignoreList []string,
) (model.EventFilterParams, error) {

	// Convert ignoreList to a set
	ignoredSet := make(map[string]struct{}, len(ignoreList))
	for _, name := range ignoreList {
		ignoredSet[name] = struct{}{}
	}

	if gc.Request.Method == http.MethodPost {
		return getEventFilterParamsFromJSON(gc, ignoredSet)
	}

	return getEventFilterParamsFromQuery(gc, ignoredSet)
}

func getEventFilterParamsFromJSON(
	gc *gin.Context,
	ignoreSet map[string]struct{},
) (model.EventFilterParams, error) {

	var params model.EventFilterParams

	var raw map[string]json.RawMessage

	err := gc.ShouldBindJSON(&raw)
	if err != nil {
		return params, err
	}

	for key := range ignoreSet {
		delete(raw, key)
	}

	data, err := json.Marshal(raw)
	if err != nil {
		return params, err
	}

	err = json.Unmarshal(data, &params)
	if err != nil {
		return params, err
	}

	if params.Start == "" {
		params.Start = time.Now().Format("2006-01-02")
	}

	return params, nil
}

func getEventFilterParamsFromQuery(
	gc *gin.Context,
	ignoreSet map[string]struct{},
) (model.EventFilterParams, error) {

	allowed := map[string]struct{}{
		"offset":               {},
		"limit":                {},
		"categories":           {},
		"start":                {},
		"end":                  {},
		"time":                 {},
		"search":               {},
		"venue":                {},
		"space_types":          {},
		"countries":            {},
		"postal_code":          {},
		"title":                {},
		"city":                 {},
		"event_types":          {},
		"genres":               {},
		"tags":                 {},
		"accessibility":        {},
		"visitor_infos":        {},
		"age":                  {},
		"price":                {},
		"lon":                  {},
		"lat":                  {},
		"radius":               {},
		"bbox":                 {},
		"last_event_start_at":  {},
		"last_event_date_uuid": {},
		"lang":                 {},
		"org_uuids":            {},
		"venue_uuids":          {},
		"space_uuids":          {},
		"event_uuids":          {},
		"geolist_region":       {},
		"portal":               {},
		"geometry":             {},
		"reverse_order":        {},
		"request_mode":         {},
	}

	err := validateAllowedQueryParams(gc, allowed)
	if err != nil {
		return model.EventFilterParams{}, err
	}

	var params model.EventFilterParams

	_, params.ReverseOrder = gc.GetQuery("reverse_order")

	params.Start, _ = GetRequestParam(gc, "start")
	if params.Start == "" {
		params.Start = time.Now().Format("2006-01-02")
	}
	params.End, _ = GetRequestParam(gc, "end")

	params.Time, _ = GetRequestParam(gc, "time")
	params.Search, _ = GetRequestParam(gc, "search")
	params.Venue, _ = GetRequestParam(gc, "venue")
	params.PostalCode, _ = GetRequestParam(gc, "postal_code")
	params.Title, _ = GetRequestParam(gc, "title")
	params.City, _ = GetRequestParam(gc, "city")

	params.Accessibility, _ = GetRequestParam(gc, "accessibility")
	params.VisitorInfos, _ = GetRequestParam(gc, "visitor_infos")
	params.Age, _ = GetRequestParam(gc, "age")
	params.Price, _ = GetRequestParam(gc, "price")

	params.LastEventStartAt, _ = GetRequestParam(gc, "last_event_start_at")

	params.LastEventDateUuid, _ = GetRequestParam(gc, "last_event_date_uuid")

	params.Lang, _ = GetRequestParam(gc, "lang")
	params.PortalUuid, _ = GetRequestParam(gc, "portal")
	params.PortalGeometryUuid, _ = GetRequestParam(gc, "geometry")

	params.GeolistRegion, _ = GetRequestParam(gc, "geolist_region")

	categories, _ := GetRequestParam(gc, "categories")
	if categories != "" {
		var err error
		params.Categories, err = app.ParseIntSliceCsv(categories)
		if err != nil {
			return params, fmt.Errorf("invalid categories: %w", err)
		}
	}

	params.SpaceTypes, _ = getStringSliceParam(gc, "space_types")
	params.Countries, _ = getStringSliceParam(gc, "countries")
	params.Tags, _ = getStringSliceParam(gc, "tags")

	params.OrgUuids, _ = getStringSliceParam(gc, "org_uuids")
	params.VenueUuids, _ = getStringSliceParam(gc, "venue_uuids")
	params.SpaceUuids, _ = getStringSliceParam(gc, "space_uuids")
	params.EventUuids, _ = getStringSliceParam(gc, "event_uuids")

	// Numeric values
	if value, exists := GetRequestParam(gc, "lon"); exists && value != "" {
		v, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return params, fmt.Errorf("lon has invalid format: %s", value)
		}
		params.Lon = &v
	}

	if value, exists := GetRequestParam(gc, "lat"); exists && value != "" {
		v, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return params, fmt.Errorf("lat has invalid format: %s", value)
		}
		params.Lat = &v
	}

	if value, exists := GetRequestParam(gc, "radius"); exists && value != "" {
		v, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return params, fmt.Errorf("radius has invalid format: %s (expected float)", value)
		}
		params.Radius = &v
	}

	if value, exists := GetRequestParam(gc, "bbox"); exists && value != "" {
		bbox, err := model.ParseBBox(value)
		if err != nil {
			return params, err
		}
		params.BBox = bbox
	}

	params.Offset, err = GetQueryInt64(gc, "offset")
	if err != nil {
		return params, err
	}

	if !isIgnored(ignoreSet, "limit") {
		params.Limit, err = GetQueryInt64(gc, "limit")
		if err != nil {
			return params, err
		}
	}

	// event_types / genres are special because only one is allowed
	params.EventTypes, _ = getIntSliceParam(gc, "event_types")
	params.Genres, _ = getIntSliceParam(gc, "genres")

	if len(params.EventTypes) > 0 && len(params.Genres) > 0 {
		return params,
			fmt.Errorf("only one of 'event_types' or 'genres' may be specified")
	}

	return params, nil
}

func getStringSliceParam(
	gc *gin.Context,
	name string,
) ([]string, error) {

	value, exists := GetRequestParam(gc, name)
	if !exists || value == "" {
		return nil, nil
	}

	parts := strings.Split(value, ",")

	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	return parts, nil
}

func getIntSliceParam(
	gc *gin.Context,
	name string,
) ([]int, error) {

	value, exists := GetRequestParam(gc, name)
	if !exists || value == "" {
		return nil, nil
	}

	parts := strings.Split(value, ",")
	result := make([]int, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)

		v, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf(
				"%s contains invalid integer: %s",
				name,
				part,
			)
		}

		result = append(result, v)
	}

	return result, nil
}

func isIgnored(
	ignoreSet map[string]struct{},
	name string,
) bool {
	_, ok := ignoreSet[name]
	return ok
}

func (h *ApiHandler) buildEventFilters(
	params model.EventFilterParams,
	useTypeFilter bool,
	mode EventFilterMode,
) (eventFilters, error) {

	filters := eventFilters{
		Args:     []interface{}{},
		ArgIndex: 1,
	}

	if params.ReverseOrder == true {
		filters.OrderByConditions = "event_sort.pagination_sort_at DESC, edp.event_date_uuid DESC"
	} else {
		filters.OrderByConditions = "event_sort.pagination_sort_at ASC, edp.event_date_uuid ASC"
	}

	var conditions []string
	var errBuild error

	// Date conditions, must be the first argument!
	dateConditionCount := 0
	if mode != EventFilterModeWeek {
		if app.IsValidDateStr(params.Start) {
			filters.DateConditions += "COALESCE(edp.event_end_at, edp.event_start_at) >= $" + strconv.Itoa(filters.ArgIndex) + "::date"
			filters.Args = append(filters.Args, params.Start)
			filters.ArgIndex++
			dateConditionCount++
		} else if params.Start != "" {
			return filters, fmt.Errorf("start has invalid format: %s (expected YYYY-MM-DD)", params.Start)
		} else {
			filters.DateConditions += "COALESCE(edp.event_end_at, edp.event_start_at) >= CURRENT_DATE"
			dateConditionCount++
		}
	}

	if len(params.Categories) > 0 {
		filters.ArgIndex, errBuild = sql_utils.BuildColumnArrayOverlapCondition(
			params.Categories,
			"ep.categories",
			filters.ArgIndex,
			&conditions,
			&filters.Args)

		if errBuild != nil {
			return filters, errBuild
		}
	}

	if app.IsValidDateStr(params.End) {
		endDate, err := time.Parse("2006-01-02", params.End)
		if err != nil {
			return filters, fmt.Errorf("end has invalid format: %s (expected YYYY-MM-DD)", endDate)
		}
		endDate = endDate.AddDate(0, 0, 1)
		if dateConditionCount > 0 {
			filters.DateConditions += " AND "
		}
		filters.DateConditions += "(" +
			"edp.event_end_at < $" + strconv.Itoa(filters.ArgIndex) +
			" OR edp.event_start_at < $" + strconv.Itoa(filters.ArgIndex) +
			")"
		filters.Args = append(filters.Args, endDate)
		filters.ArgIndex++

	} else if params.End != "" {
		return filters, fmt.Errorf("end has invalid format: %s (expected YYYY-MM-DD)", params.End)
	}

	if params.LastEventStartAt != "" || params.LastEventDateUuid != "" {

		if params.LastEventStartAt == "" || params.LastEventDateUuid == "" {
			return filters, errors.New(
				"last_event_start_at and last_event_date_uuid must be provided together",
			)
		}

		if dateConditionCount > 0 {
			filters.DateConditions += " AND "
		}

		// Only the event list query defines the calculated sort key. Other
		// queries retain their existing filter on the original event start.
		cursorStartColumn := "edp.event_start_at"
		if mode == EventFilterModeList {
			cursorStartColumn = "event_sort.pagination_sort_at"
		}

		cursorOperator := ">"
		if params.ReverseOrder == true {
			cursorOperator = "<"
		}

		filters.DateConditions +=
			"(" + cursorStartColumn + ", edp.event_date_uuid) " + cursorOperator + " ($" +
				strconv.Itoa(filters.ArgIndex) +
				"::timestamp, $" +
				strconv.Itoa(filters.ArgIndex+1) +
				"::uuid)"

		filters.Args = append(
			filters.Args,
			params.LastEventStartAt,
			params.LastEventDateUuid,
		)

		filters.ArgIndex += 2
	}

	// debugf("dateConditions: %s", filters.DateConditions)

	// Other conditions
	filters.ArgIndex, errBuild = sql_utils.BuildTimeCondition(
		params.Time,
		"edp.start_time",
		"time",
		filters.ArgIndex,
		&conditions,
		&filters.Args)
	if errBuild != nil {
		return filters, errBuild
	}

	// Search condition
	if params.Search != "" {
		filters.SearchRankSelect,
			filters.ArgIndex = buildSearchFilter(
			params.Search,
			filters.ArgIndex,
			&filters.Args,
			&conditions,
		)
	} else {
		filters.SearchRankSelect = "1 AS search_rank"
	}

	filters.ArgIndex, errBuild = sql_utils.BuildSanitizedIlikeCondition(
		params.Title,
		"ep.title",
		"title",
		filters.ArgIndex,
		&conditions,
		&filters.Args)
	if errBuild != nil {
		return filters, errBuild
	}

	if len(params.Countries) > 0 {
		countryCodesStr := strings.Join(params.Countries, ",")
		filters.ArgIndex, errBuild = sql_utils.BuildInConditionForStringSlice(
			countryCodesStr,
			"COALESCE(edp.venue_country, ep.venue_country) = ANY($%d::text[])", // "column_name && $%d::text[]",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if params.PostalCode != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildLikeConditions(
			params.PostalCode,
			"COALESCE(edp.venue_postal_code, ep.venue_postal_code)",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if params.City != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildSanitizedIlikeConditions(
			params.City,
			"COALESCE(edp.venue_city, ep.venue_city)",
			"city",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if params.Venue != "" {
		filters.ArgIndex, errBuild = sql_utils.BuildSanitizedIlikeConditions(
			params.Venue,
			"COALESCE(edp.venue_name, ep.venue_name)",
			"venue",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if len(params.SpaceTypes) > 0 {
		spaceTypesStr := strings.Join(params.SpaceTypes, ",")
		filters.ArgIndex, errBuild = sql_utils.BuildInConditionForStringSlice(
			spaceTypesStr,
			"COALESCE(edp.space_type, ep.space_type) = ANY($%d::text[])",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if params.Lon != nil && params.Lat != nil {
		filters.ArgIndex, errBuild = sql_utils.BuildGeoRadiusCondition(
			params.Lon,
			params.Lat,
			params.Radius,
			"COALESCE(edp.venue_point, ep.venue_point)",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if params.BBox != nil {
		filters.ArgIndex, errBuild = sql_utils.BuildGeoBBoxCondition(
			params.BBox,
			"COALESCE(edp.venue_point, ep.venue_point)",
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	filters.ArgIndex, errBuild = sql_utils.BuildContainedInColumnIntRangeCondition(
		params.Age,
		"ep.min_age",
		"ep.max_age",
		filters.ArgIndex,
		&conditions,
		&filters.Args)
	if errBuild != nil {
		return filters, errBuild
	}

	filters.ArgIndex, errBuild = sql_utils.BuildPriceCondition(
		params.Price,
		"ep.price_type",
		"ep.currency",
		"ep.min_price",
		"ep.max_price",
		"price",
		filters.ArgIndex,
		&conditions,
		&filters.Args)
	if errBuild != nil {
		return filters, errBuild
	}

	filters.ArgIndex, errBuild = sql_utils.BuildBitmaskCondition(
		params.Accessibility,
		"edp.space_accessibility_flags",
		"accessibility",
		filters.ArgIndex,
		&conditions,
		&filters.Args)
	if errBuild != nil {
		return filters, errBuild
	}

	filters.ArgIndex, errBuild = sql_utils.BuildBitmaskCondition(
		params.VisitorInfos,
		"ep.visitor_info_flags",
		"visitor_infos",
		filters.ArgIndex,
		&conditions,
		&filters.Args)
	if errBuild != nil {
		return filters, errBuild
	}

	if len(params.EventTypes) > 0 {
		filters.ArgIndex, errBuild = sql_utils.BuildJSONArrayIntCondition(
			"or",
			params.EventTypes,
			"types",
			0, // index 0 = type_id
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if len(params.Genres) > 0 {
		filters.ArgIndex, errBuild = sql_utils.BuildJSONArrayIntCondition(
			"or",
			params.Genres,
			"types",
			1, // index 1 = genre_id
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if len(params.Tags) > 0 {
		tagsStr := strings.Join(params.Tags, ",")
		filters.ArgIndex, errBuild = sql_utils.BuildInConditionForStringSlice(
			tagsStr,
			"tags && $%d::text[]", // Array overlap operator
			filters.ArgIndex,
			&conditions,
			&filters.Args,
		)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if len(params.OrgUuids) > 0 {
		filters.ArgIndex, errBuild = sql_utils.BuildColumnInUuidCondition(
			params.OrgUuids,
			"ep.org_uuid",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if len(params.VenueUuids) > 0 {
		filters.ArgIndex, errBuild = sql_utils.BuildColumnInUuidCondition(
			params.VenueUuids,
			"COALESCE(edp.venue_uuid, ep.venue_uuid)",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if len(params.SpaceUuids) > 0 {
		filters.ArgIndex, errBuild = sql_utils.BuildColumnInUuidCondition(
			params.SpaceUuids,
			"COALESCE(edp.space_uuid, ep.space_uuid)",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	if len(params.EventUuids) > 0 {
		filters.ArgIndex, errBuild = sql_utils.BuildColumnInUuidCondition(
			params.EventUuids,
			"edp.event_uuid",
			filters.ArgIndex,
			&conditions,
			&filters.Args)
		if errBuild != nil {
			return filters, errBuild
		}
	}

	// Join all conditions
	if len(conditions) > 0 {
		filters.ConditionsStr = " AND " + strings.Join(conditions, " AND ")
	}

	// Build limit/offset clause
	filters.LimitClause,
		filters.ArgIndex,
		errBuild =
		sql_utils.BuildLimitOffsetClause(
			params.Limit,
			params.Offset,
			filters.ArgIndex,
			&filters.Args)
	if errBuild != nil {
		return filters, errBuild
	}

	// Geolist, uses the filters.PortalJoin/filters.PortalConditions
	if params.GeolistRegion != "" {
		parts := strings.Split(params.GeolistRegion, ",")
		if len(parts) != 3 {
			return filters, errors.New("geolist_region must contain 3 parts")
		}

		countrySlug := parts[0]
		stateSlug := parts[1]
		regionSlug := parts[2]

		pattern := `
			JOIN %s.geolist_country glc ON glc.slug = $%d
			JOIN %s.geolist_state gls ON gls.country_code = glc.code AND gls.slug = $%d
			JOIN %s.geolist_region glr ON glr.country_code = glc.code AND glr.state_code = gls.code AND glr.slug = $%d
		`
		filters.Args = append(filters.Args, countrySlug, stateSlug, regionSlug)
		filters.PortalJoin = fmt.Sprintf(
			pattern,
			h.DbSchema, filters.ArgIndex,
			h.DbSchema, filters.ArgIndex+1,
			h.DbSchema, filters.ArgIndex+2)
		filters.ArgIndex += 3

		filters.PortalConditions = "AND ST_Covers(glr.geometry, COALESCE(edp.venue_point, ep.venue_point))"
	}

	// Portal
	if params.PortalUuid != "" {
		if params.GeolistRegion != "" {
			return filters, errors.New("portal and geolist_region filters cannot be used together")
		}

		// Portal UUID
		filters.Args = append(filters.Args, params.PortalUuid)
		portalArgIndex := filters.ArgIndex
		filters.ArgIndex++

		filters.PortalJoin = fmt.Sprintf(`
			JOIN %s.portal p
				ON p.uuid = $%d::uuid
		`, h.DbSchema, portalArgIndex)

		// Optional geometry UUID
		if params.PortalGeometryUuid != "" {
			filters.Args = append(filters.Args, params.PortalGeometryUuid)
			geometryArgIndex := filters.ArgIndex
			filters.ArgIndex++

			filters.PortalJoin += fmt.Sprintf(`
	            LEFT JOIN %s.portal_geometry pg
    	            ON pg.uuid = $%d::uuid
				`, h.DbSchema, geometryArgIndex)
		} else {
			filters.PortalJoin += fmt.Sprintf(`
	            LEFT JOIN %s.portal_geometry pg
					ON pg.portal_uuid = p.uuid
						AND pg.parent_uuid IS NULL
        		`, h.DbSchema)
		}

		filters.PortalConditions = app.UranusInstance.SqlPortalCondition
	}

	return filters, nil
}
