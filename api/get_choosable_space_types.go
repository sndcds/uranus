package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableSpaceTypes returns the available space types grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns space type keys, translated names, and descriptions.
//   - Groups the results by language.
//   - Orders space types alphabetically by translated name.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of space types per language
//     as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableSpaceTypes(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-space-types")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT sti.iso_639_1, st.key, sti.name, sti.description
		FROM %s.space_type_i18n sti
		JOIN %s.space_type st ON st.key = sti.key
		WHERE sti.iso_639_1 = ANY($1::text[])
		ORDER BY sti.iso_639_1, LOWER(sti.name)`,
		h.DbSchema,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type SpaceType struct {
		Key         string  `json:"key"`
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	// Initialize an empty result for every requested language.
	spaceTypes := make(map[string][]SpaceType, len(languages))
	for _, language := range languages {
		spaceTypes[language] = make([]SpaceType, 0)
	}

	for rows.Next() {
		var (
			lang      string
			spaceType SpaceType
		)

		if err := rows.Scan(
			&lang,
			&spaceType.Key,
			&spaceType.Name,
			&spaceType.Description,
		); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		spaceTypes[lang] = append(spaceTypes[lang], spaceType)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of space types per language.
	typeCount := make(map[string]int, len(spaceTypes))
	for language, items := range spaceTypes {
		typeCount[language] = len(items)
	}

	apiRequest.SetMeta("space_type_count", typeCount)
	apiRequest.Success(http.StatusOK, spaceTypes)
}
