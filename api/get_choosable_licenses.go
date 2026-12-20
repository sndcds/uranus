package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableLicenseTypes returns the available license types grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns license keys, translated names, and descriptions.
//   - Groups the results by language.
//   - Orders license types by key.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of license types per language
//     as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableLicenseTypes(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-license-types")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT iso_639_1, key, name, description
		FROM %s.license_i18n
		WHERE iso_639_1 = ANY($1::text[])
		ORDER BY iso_639_1, key`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type License struct {
		Key         *string `json:"key"`
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	// Initialize an empty result for every requested language.
	licenses := make(map[string][]License, len(languages))
	for _, language := range languages {
		licenses[language] = make([]License, 0)
	}

	for rows.Next() {
		var (
			lang    string
			license License
		)

		if err := rows.Scan(
			&lang,
			&license.Key,
			&license.Name,
			&license.Description,
		); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		licenses[lang] = append(licenses[lang], license)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of license types per language.
	typeCount := make(map[string]int, len(licenses))
	for language, items := range licenses {
		typeCount[language] = len(items)
	}

	apiRequest.SetMeta("license_type_count", typeCount)
	apiRequest.Success(http.StatusOK, licenses)
}
