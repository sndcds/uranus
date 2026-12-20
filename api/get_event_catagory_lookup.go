package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetEventCategoryLookup returns translated event categories grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated language codes through the lang
//     query parameter.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Groups categories by language and category ID.
//   - Returns each category ID together with its translated name.
//   - Orders the database results by language and category ID.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventCategoryLookup(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-event-category-lookup")

	type category struct {
		Name string `json:"name"`
	}

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := `
		SELECT category_id, iso_639_1, name
		FROM ` + h.DbSchema + `.event_category
		WHERE ($1::text[] IS NULL OR iso_639_1 = ANY($1))
		ORDER BY iso_639_1, category_id`

	rows, err := h.DbPool.Query(gc, query, languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.Error(http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	// build nested structure: lang -> category_id -> category{name}
	filteredData := make(map[string]map[string]category)

	for rows.Next() {
		var id int
		var lang, name string

		err := rows.Scan(&id, &lang, &name)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.Error(http.StatusInternalServerError, "failed to scan row: "+err.Error())
			return
		}

		if _, ok := filteredData[lang]; !ok {
			filteredData[lang] = make(map[string]category)
		}

		filteredData[lang][strconv.Itoa(id)] = category{
			Name: name,
		}
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.Error(http.StatusInternalServerError, "row iteration error: "+err.Error())
		return
	}

	apiRequest.Success(http.StatusOK, filteredData)
}
