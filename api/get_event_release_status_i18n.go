package api

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// EventReleaseStatusOption represents a single event release status option.
//
// Purpose:
//   - Defines the key and translated name of an event release status.
type EventReleaseStatusOption struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// GetEventReleaseStatusI18n returns translated event release statuses for the
// requested languages.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns event release status translations grouped by language.
//   - Includes all requested languages, even when no translations are available.
//   - Returns the status keys in their configured display order.
//   - Includes the requested languages as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventReleaseStatusI18n(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "event-release-status-i18n")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT iso_639_1, key, name, "order"
		FROM %s.event_release_status_i18n
		WHERE iso_639_1 = ANY($1::text[])
		ORDER BY iso_639_1, "order"`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	// Initialize the translation map for all requested languages.
	i18n := make(map[string]map[string]string, len(languages))
	for _, language := range languages {
		i18n[language] = make(map[string]string)
	}

	// Capture the display order for each status key.
	orderMap := make(map[string]int)

	for rows.Next() {
		var (
			iso   string
			key   string
			name  string
			order int
		)

		if err := rows.Scan(&iso, &key, &name, &order); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		i18n[iso][key] = name

		// The order is assumed to be identical across languages.
		if _, exists := orderMap[key]; !exists {
			orderMap[key] = order
		}
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Sort status keys by their configured display order.
	type KeyOrder struct {
		Key   string
		Order int
	}

	keyOrders := make([]KeyOrder, 0, len(orderMap))
	for key, order := range orderMap {
		keyOrders = append(keyOrders, KeyOrder{
			Key:   key,
			Order: order,
		})
	}

	sort.Slice(keyOrders, func(i, j int) bool {
		if keyOrders[i].Order == keyOrders[j].Order {
			return keyOrders[i].Key < keyOrders[j].Key
		}
		return keyOrders[i].Order < keyOrders[j].Order
	})

	orderSlice := make([]string, 0, len(keyOrders))
	for _, item := range keyOrders {
		orderSlice = append(orderSlice, item.Key)
	}

	response := map[string]interface{}{
		"i18n":  i18n,
		"order": orderSlice,
	}

	apiRequest.Success(http.StatusOK, response)
}
