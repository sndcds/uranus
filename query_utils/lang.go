package query_utils

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// GetLanguagesIso639_1 returns the requested language codes from the lang query parameter.
//
// Purpose:
//   - Accepts comma-separated ISO 639-1 language codes.
//   - Uses the supplied default languages when the parameter is missing or empty.
//   - Trims whitespace and converts language codes to lowercase.
//   - Ignores empty entries.
//   - Returns an error if a non-empty language code is not exactly two letters.
//   - Returns the fallback languages if no valid entries remain.
//
// Status: Active
// Tested: Not verified
func GetLanguagesIso639_1(gc *gin.Context, defaultLanguages string) ([]string, error) {
	lang := gc.DefaultQuery("lang", defaultLanguages)

	languages, err := splitLanguages(lang)
	if err != nil {
		return nil, err
	}

	if len(languages) == 0 {
		languages, err = splitLanguages(defaultLanguages)
		if err != nil {
			return nil, fmt.Errorf("invalid default languages: %w", err)
		}
	}

	return languages, nil
}

func splitLanguages(lang string) ([]string, error) {
	parts := strings.Split(lang, ",")

	languages := make([]string, 0, len(parts))
	for _, language := range parts {
		language = strings.ToLower(strings.TrimSpace(language))

		if language == "" {
			continue
		}

		if len(language) != 2 {
			return nil, fmt.Errorf("invalid language code %q: must be exactly two letters", language)
		}

		for _, char := range language {
			if char < 'a' || char > 'z' {
				return nil, fmt.Errorf("invalid language code %q: must contain only letters", language)
			}
		}

		languages = append(languages, language)
	}

	return languages, nil
}
