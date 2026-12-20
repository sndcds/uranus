package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableLanguages returns the available languages grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns language codes and their translated names.
//   - Groups the results by the requested display language.
//   - Orders languages alphabetically by translated name.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of available languages per
//     language as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableLanguages(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-languages")
	ctx := gc.Request.Context()

	displayLanguages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", displayLanguages)

	query := fmt.Sprintf(`
		SELECT name_iso_639_1, code_iso_639_1, name
		FROM %s.language
		WHERE name_iso_639_1 = ANY($1::text[])
		ORDER BY name_iso_639_1, LOWER(name)`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, displayLanguages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type Language struct {
		Id   *string `json:"id"`
		Name *string `json:"name"`
	}

	// Initialize an empty result for every requested display language.
	languages := make(map[string][]Language, len(displayLanguages))
	for _, language := range displayLanguages {
		languages[language] = make([]Language, 0)
	}

	for rows.Next() {
		var (
			displayLanguage string
			language        Language
		)

		if err := rows.Scan(
			&displayLanguage,
			&language.Id,
			&language.Name,
		); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		languages[displayLanguage] = append(languages[displayLanguage], language)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of available languages per display language.
	languageCount := make(map[string]int, len(languages))
	for language, items := range languages {
		languageCount[language] = len(items)
	}

	apiRequest.SetMeta("language_count", languageCount)
	apiRequest.Success(http.StatusOK, languages)
}
