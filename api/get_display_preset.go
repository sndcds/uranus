package api

import (
	"errors"
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/model"
)

// GetDisplayPreset returns a display preset identified by its UUID and access
// code.
//
// Purpose:
//   - Requires a display preset UUID as a request parameter.
//   - Requires an access code of at least four characters.
//   - Retrieves the display preset when both the UUID and access code match.
//   - Returns the preset's organization, name, description, display mode, and
//     options.
//   - Returns Not Found if no matching display preset exists.
//
// TODO:
//   - The display preset structure, functionality, and intended usage are still
//     in the design process.
//   - Review and finalize the API and data model once the design has been
//     established.
//
// Status: In Development
// Tested: Not verified
func (h *ApiHandler) GetDisplayPreset(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-display-preset")
	ctx := gc.Request.Context()

	presetUuid, ok := apiRequest.RequiredParam(gc, "displayPresetUuid")
	if !ok {
		return
	}

	code := gc.Query("code")
	if utf8.RuneCountInString(code) < 4 {
		apiRequest.Error(
			http.StatusBadRequest,
			"code must be at least 4 characters")
		return
	}

	query := fmt.Sprintf(`
		SELECT uuid, org_uuid, name, description, display_mode, options
		FROM %s.display_preset
		WHERE uuid = $1::uuid AND code = $2
		`,
		h.DbSchema)

	debugf(query)

	var preset model.DisplayPreset
	err := h.DbPool.QueryRow(
		ctx, query, presetUuid, code).Scan(
		&preset.Uuid,
		&preset.OrgUuid,
		&preset.Name,
		&preset.Description,
		&preset.DisplayMode,
		&preset.Options,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			apiRequest.Error(http.StatusNotFound, "display preset not found")
			return
		}

		apiRequest.Error(
			http.StatusInternalServerError,
			"failed to load display preset")
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"display_preset": preset,
		},
	)
}
