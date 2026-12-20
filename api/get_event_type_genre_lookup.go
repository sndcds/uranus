package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/query_utils"
)

// GetEventTypeGenreLookup returns event types and their associated genres
// grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated language codes through the lang query
//     parameter.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns event types and their associated genres for each requested
//     language.
//   - Includes translated type and genre names.
//   - Returns the number of event types per language as response metadata.
//   - Ensures that languages without genre entries return an empty JSON object
//     for genres.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventTypeGenreLookup(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-event-type-genre-lookup")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	rows, err := h.DbPool.Query(
		ctx,
		app.UranusInstance.SqlGetEventTypeGenreLookup,
		languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type LanguageLookup struct {
		Types json.RawMessage `json:"types"`
	}

	result := map[string]LanguageLookup{}

	// Number of event types per language.
	typeCount := map[string]int{}

	for rows.Next() {
		var (
			lang  string
			types json.RawMessage
		)

		err := rows.Scan(&lang, &types)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		// Defensive: ensure non-null JSON.
		if types == nil {
			types = json.RawMessage(`{}`)
		}

		result[lang] = LanguageLookup{
			Types: types,
		}

		// Count the event types in the JSON object.
		var typeMap map[string]json.RawMessage
		err = json.Unmarshal(types, &typeMap)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		typeCount[lang] = len(typeMap)
	}

	err = rows.Err()
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	apiRequest.SetMeta("event_type_count", typeCount)
	apiRequest.Success(http.StatusOK, result)
}
