package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableLegalForms returns the available legal forms grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns legal form keys, translated names, and descriptions.
//   - Groups the results by language.
//   - Orders legal forms alphabetically by translated name.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of legal forms per language
//     as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableLegalForms(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-legal-forms")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT lfi.iso_639_1, lf.key, lfi.name, lfi.description
		FROM %s.legal_form_i18n lfi
		JOIN %s.legal_form lf ON lf.key = lfi.key
		WHERE lfi.iso_639_1 = ANY($1::text[])
		ORDER BY lfi.iso_639_1, LOWER(lfi.name)`,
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

	type LegalForm struct {
		Key         string  `json:"key"`
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	// Initialize an empty result for every requested language.
	legalForms := make(map[string][]LegalForm, len(languages))
	for _, language := range languages {
		legalForms[language] = make([]LegalForm, 0)
	}

	for rows.Next() {
		var (
			lang      string
			legalForm LegalForm
		)

		if err := rows.Scan(
			&lang,
			&legalForm.Key,
			&legalForm.Name,
			&legalForm.Description,
		); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		legalForms[lang] = append(legalForms[lang], legalForm)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of legal forms per language.
	typeCount := make(map[string]int, len(legalForms))
	for language, items := range legalForms {
		typeCount[language] = len(items)
	}

	apiRequest.SetMeta("legal_form_count", typeCount)
	apiRequest.Success(http.StatusOK, legalForms)
}
