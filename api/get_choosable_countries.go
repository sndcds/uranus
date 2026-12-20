package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableCountries returns the available countries grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns country codes and translated country names.
//   - Groups the results by language.
//   - Orders countries alphabetically by translated country name.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of countries per language as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableCountries(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-countries")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT iso_639_1, code, name
		FROM %s.country
		WHERE iso_639_1 = ANY($1::text[])
		ORDER BY iso_639_1, name`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type Country struct {
		Code *string `json:"country_code"`
		Name *string `json:"country_name"`
	}

	// Initialize an empty result for every requested language.
	countries := make(map[string][]Country, len(languages))
	for _, language := range languages {
		countries[language] = make([]Country, 0)
	}

	for rows.Next() {
		var (
			lang    string
			country Country
		)

		if err := rows.Scan(&lang, &country.Code, &country.Name); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		countries[lang] = append(countries[lang], country)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of countries per language.
	countryCount := make(map[string]int, len(countries))
	for language, items := range countries {
		countryCount[language] = len(items)
	}

	apiRequest.SetMeta("country_count", countryCount)
	apiRequest.Success(http.StatusOK, countries)
}
