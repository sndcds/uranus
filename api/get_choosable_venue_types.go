package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/query_utils"
)

// GetChoosableVenueTypes returns the available venue types grouped by language.
//
// Purpose:
//   - Accepts one or more comma-separated ISO 639-1 language codes.
//   - Defaults to Danish, German, and English when no language is specified.
//   - Returns venue type keys, translated names, and descriptions.
//   - Groups the results by language.
//   - Orders venue types alphabetically by translated name.
//   - Includes all requested languages, even when no translations are available.
//   - Includes the requested languages and number of venue types per language as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableVenueTypes(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-venue-types")
	ctx := gc.Request.Context()

	languages, err := query_utils.GetLanguagesIso639_1(gc, "da,de,en")
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	apiRequest.SetMeta("languages", languages)

	query := fmt.Sprintf(`
		SELECT vti.iso_639_1, vt.key, vti.name, vti.description
		FROM %s.venue_type_i18n vti
		JOIN %s.venue_type vt ON vt.key = vti.key
		WHERE vti.iso_639_1 = ANY($1::text[])
		ORDER BY vti.iso_639_1, LOWER(vti.name)`,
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

	type VenueType struct {
		Key         string  `json:"key"`
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	// Initialize an empty result for every requested language.
	venueTypes := make(map[string][]VenueType, len(languages))
	for _, language := range languages {
		venueTypes[language] = make([]VenueType, 0)
	}

	for rows.Next() {
		var (
			lang      string
			venueType VenueType
		)

		if err := rows.Scan(
			&lang,
			&venueType.Key,
			&venueType.Name,
			&venueType.Description,
		); err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.DatabaseError()
			return
		}

		venueTypes[lang] = append(venueTypes[lang], venueType)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.DatabaseError()
		return
	}

	// Number of venue types per language.
	typeCount := make(map[string]int, len(venueTypes))
	for language, items := range venueTypes {
		typeCount[language] = len(items)
	}

	apiRequest.SetMeta("venue_type_count", typeCount)
	apiRequest.Success(http.StatusOK, venueTypes)
}
