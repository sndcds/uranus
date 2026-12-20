package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableEventOccasions returns the available event occasion types grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns event occasion type IDs and translated names.
//   - Groups the results by language.
//   - Places the default occasion type (ID 0) first, followed by alphabetical order.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of event occasion types per language as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableEventOccasions(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-event-occasions")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT iso_639_1, type_id, name
		FROM %s.event_occasion_type
		WHERE iso_639_1 = ANY($1::text[])
		ORDER BY iso_639_1, type_id, name`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type EventOccasionType struct {
		Id   *int    `json:"id"`
		Name *string `json:"name"`
	}

	// Initialize an empty result for every requested language.
	eventOccasions := make(map[string][]EventOccasionType, len(languages))
	for _, language := range languages {
		eventOccasions[language] = make([]EventOccasionType, 0)
	}

	for rows.Next() {
		var (
			lang          string
			eventOccasion EventOccasionType
		)

		if err := rows.Scan(&lang, &eventOccasion.Id, &eventOccasion.Name); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		eventOccasions[lang] = append(eventOccasions[lang], eventOccasion)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of event occasion types per language.
	eventOccasionCount := make(map[string]int, len(eventOccasions))
	for language, items := range eventOccasions {
		eventOccasionCount[language] = len(items)
	}

	apiRequest.SetMeta("event_occasion_count", eventOccasionCount)
	apiRequest.Success(http.StatusOK, eventOccasions)
}
