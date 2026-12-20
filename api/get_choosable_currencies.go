package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableCurrencies returns the available currencies grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns currency codes and translated names.
//   - Groups the results by language.
//   - Orders currencies alphabetically by translated name.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of currencies per language as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableCurrencies(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-currencies")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT iso_639_1, code, name
		FROM %s.currency
		WHERE iso_639_1 = ANY($1::text[])
		ORDER BY iso_639_1, LOWER(name)`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, languages)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type Currency struct {
		Id   *string `json:"id"`
		Name *string `json:"name"`
	}

	// Initialize an empty result for every requested language.
	currencies := make(map[string][]Currency, len(languages))
	for _, language := range languages {
		currencies[language] = make([]Currency, 0)
	}

	for rows.Next() {
		var (
			lang     string
			currency Currency
		)

		if err := rows.Scan(&lang, &currency.Id, &currency.Name); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		currencies[lang] = append(currencies[lang], currency)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of currencies per language.
	currencyCount := make(map[string]int, len(currencies))
	for language, items := range currencies {
		currencyCount[language] = len(items)
	}

	apiRequest.SetMeta("currency_count", currencyCount)
	apiRequest.Success(http.StatusOK, currencies)
}
