package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/model"
	"github.com/sndcds/uranus/query_utils"
)

// GetVisitorInfoFlags returns translated visitor information flags grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns visitor information flag IDs, topic IDs, and translated names.
//   - Groups the results by language.
//   - Orders flags by topic ID and flag ID.
//   - Includes all requested languages, even when no flags are available.
//   - Includes the requested languages and number of flags per language as response metadata.
//
// Status: Active
// Tested: Not verified
func (h *ApiHandler) GetVisitorInfoFlags(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-visitor-info-flags")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT
			iso_639_1,
			flag AS id,
			topic_id,
			name
		FROM %s.visitor_information_flag
		WHERE iso_639_1 = ANY($1::text[])
		ORDER BY iso_639_1, topic_id, flag
	`, h.DbSchema)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	visitorInfoFlags := make(map[string][]model.VisitorInfoFlag, len(languages))
	flagCounts := make(map[string]int, len(languages))

	// Initialize every requested language, including languages without results.
	for _, lang := range languages {
		visitorInfoFlags[lang] = make([]model.VisitorInfoFlag, 0)
		flagCounts[lang] = 0
	}

	for rows.Next() {
		var lang string
		var flag model.VisitorInfoFlag

		if err := rows.Scan(
			&lang,
			&flag.Id,
			&flag.TopicId,
			&flag.Name,
		); err != nil {
			apiRequest.InternalServerError()
			return
		}

		visitorInfoFlags[lang] = append(visitorInfoFlags[lang], flag)
		flagCounts[lang]++
	}

	if err := rows.Err(); err != nil {
		apiRequest.InternalServerError()
		return
	}

	apiRequest.SetMeta("flag_counts", flagCounts)
	apiRequest.Success(http.StatusOK, visitorInfoFlags)
}
