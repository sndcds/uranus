package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
)

var allowedEntryAccessContexts = map[string]bool{
	"event": true,
}

var allowedEntryAccessModes = map[string]bool{
	"hour":  true,
	"day":   true,
	"week":  true,
	"month": true,
}

var allowedEntryAccessSources = map[string]bool{
	"frontend": true,
	"crawler":  true,
}

var allowedEntryAccessRequestModes = map[string]bool{
	"client": true,
	"ssr":    true,
}

var allowedEntryAccessOrigins = map[string]bool{
	"https://kulturbytes.de": true,
	"null":                   true, // Represents SQL NULL.
}

// AdminGetEntryAccessStats Returns aggregated entry access statistics.
// Supports hourly, daily, weekly and monthly aggregation with optional filters
// for context, source, request mode and origin.
//
// Status: Active
// Tested: Verified
// Permission checks: Admin authentication required.
//
// TODO:
//   - Add support for explicitly granting access to selected users.
func (h *ApiHandler) AdminGetEntryAccessStats(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-entry-access-stats")
	ctx := gc.Request.Context()

	//--------------------------------------------------------------------------
	//  Parameters
	//--------------------------------------------------------------------------

	contexts := gc.QueryArray("context")
	startDateStr := gc.Query("start_date")
	mode := gc.Query("mode")

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		gc.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date. Expected YYYY-MM-DD."})
		return
	}

	if !allowedEntryAccessModes[mode] {
		gc.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mode."})
		return
	}

	sources := gc.QueryArray("sources")
	requestModes := gc.QueryArray("request_mode")
	origins := gc.QueryArray("origins")

	//--------------------------------------------------------------------------
	//  Validate filters
	//--------------------------------------------------------------------------

	validate := func(values []string, allowed map[string]bool) bool {
		for _, value := range values {
			if !allowed[value] {
				return false
			}
		}
		return true
	}

	if !validate(contexts, allowedEntryAccessContexts) ||
		!validate(sources, allowedEntryAccessSources) ||
		!validate(requestModes, allowedEntryAccessRequestModes) ||
		!validate(origins, allowedEntryAccessOrigins) {

		gc.JSON(http.StatusBadRequest, gin.H{"error": "Invalid filter value."})
		return
	}

	//--------------------------------------------------------------------------
	//  Query
	//--------------------------------------------------------------------------

	query := `
		SELECT
			date_trunc($1, requested_at) AS period,
			COUNT(*) AS count
		FROM uranus.entry_access
		WHERE
			requested_at >= $2
			AND (
			    COALESCE(cardinality($3::text[]), 0) = 0
		    	OR source = ANY($3::text[])
			)
			AND (
			    COALESCE(cardinality($4::text[]), 0) = 0
				OR request_mode = ANY($4::text[])
			)
			AND (
			    COALESCE(cardinality($5::text[]), 0) = 0
				OR origin = ANY($5::text[])
				OR ('null' = ANY($5::text[]) AND origin IS NULL)
			)
			AND (
			    COALESCE(cardinality($6::text[]), 0) = 0
				OR context = ANY($6::text[])
			)
		GROUP BY period
		ORDER BY period
	`

	debugf("query: %s", query)
	debugf("mode: %s", mode)
	debugf("startDate: %s", startDate)
	debugf("contexts: %s", contexts)
	debugf("sources: %s", sources)
	debugf("requestModes: %s", requestModes)
	debugf("origins: %s", origins)

	rows, err := h.DbPool.Query(
		ctx,
		query,
		mode,
		startDate,
		sources,
		requestModes,
		origins,
		contexts,
	)

	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	//--------------------------------------------------------------------------
	//  Results
	//--------------------------------------------------------------------------

	type EntryAccessStat struct {
		Period time.Time `json:"period"`
		Count  int64     `json:"count"`
	}

	results := make([]EntryAccessStat, 0)

	for rows.Next() {
		var item EntryAccessStat

		if err := rows.Scan(&item.Period, &item.Count); err != nil {
			apiRequest.InternalServerError()
			return
		}

		results = append(results, item)
	}

	if rows.Err() != nil {
		apiRequest.InternalServerError()
		return
	}

	gc.JSON(http.StatusOK, results)
}
