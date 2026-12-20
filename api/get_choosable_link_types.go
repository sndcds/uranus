package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableLinkTypes returns the available link types grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated language codes through the lang query
//     parameter.
//   - Defaults to English when no language is specified.
//   - Returns link type keys and translated names for each requested language.
//   - Groups the results by language.
//   - Orders the results alphabetically by link type name, case-insensitively.
//   - Includes the requested languages and number of link types per language as
//     response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableLinkTypes(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-link-types")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(
		`SELECT iso_639_1, key, name
		FROM %s.link_type_i18n
		WHERE iso_639_1 = ANY($1::text[])
		ORDER BY iso_639_1, LOWER(name)`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	type LinkType struct {
		Key  *string `json:"key"`
		Name *string `json:"name"`
	}

	// Initialize an empty array for each requested language.
	linkTypes := make(map[string][]LinkType, len(languages))
	for _, language := range languages {
		linkTypes[language] = make([]LinkType, 0)
	}

	for rows.Next() {
		var (
			lang     string
			linkType LinkType
		)

		if err := rows.Scan(
			&lang,
			&linkType.Key,
			&linkType.Name,
		); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}

		linkTypes[lang] = append(linkTypes[lang], linkType)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	// Number of link types per language.
	typeCount := make(map[string]int, len(linkTypes))
	for language, items := range linkTypes {
		typeCount[language] = len(items)
	}

	apiRequest.SetMeta("link_type_count", typeCount)
	apiRequest.Success(http.StatusOK, linkTypes)
}
