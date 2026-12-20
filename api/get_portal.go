package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus-utils/uuid"
	"github.com/sndcds/uranus/app"
)

// GetPortal returns a portal identified by its UUID or slug.
//
// Purpose:
//   - Requires a portal identifier as a request parameter.
//   - Resolves the identifier as a UUIDv7 when valid, otherwise as a slug.
//   - Retrieves the portal's organization, descriptive, filtering, and
//     configuration data.
//   - Includes image and logo URLs when available.
//   - Returns the portal data as a structured JSON response.
//   - Returns an error if the portal cannot be found or retrieved.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetPortal(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-portal")
	ctx := gc.Request.Context()

	portalIdentifier, ok := apiRequest.RequiredParam(gc, "portalIdentifier")
	if !ok {
		return
	}

	var condition string
	if uuid7_utils.IsValidUuidv7(portalIdentifier) {
		condition = "WHERE uuid = $1::uuid"
	} else {
		condition = "WHERE slug = $1::text"
	}

	query := strings.Replace(
		app.UranusInstance.SqlGetPortal,
		"{{condition}}",
		condition,
		1)

	var portal struct {
		Uuid               string           `json:"uuid"`
		Slug               *string          `json:"slug"`
		OrgUuid            string           `json:"org_uuid"`
		Name               string           `json:"name"`
		Description        *string          `json:"description,omitempty"`
		GeographicFilter   *string          `json:"geographic_filter,omitempty"`
		OrgFilter          *string          `json:"org_filter,omitempty"`
		Filter             json.RawMessage  `json:"filter,omitempty"`
		WebLogoUrl         *string          `json:"web_logo_url,omitempty"`
		MainImageUrl       *string          `json:"main_image_url,omitempty"`
		BackgroundImageUrl *string          `json:"background_image_url,omitempty"`
		FooterLogoUrl      *string          `json:"footer_logo_url,omitempty"`
		Config             *json.RawMessage `json:"config,omitempty"`
	}

	err := h.DbPool.QueryRow(
		ctx,
		query,
		portalIdentifier,
	).Scan(
		&portal.Uuid,
		&portal.Slug,
		&portal.OrgUuid,
		&portal.Name,
		&portal.Description,
		&portal.GeographicFilter,
		&portal.OrgFilter,
		&portal.Filter,
		&portal.WebLogoUrl,
		&portal.MainImageUrl,
		&portal.BackgroundImageUrl,
		&portal.FooterLogoUrl,
		&portal.Config,
	)

	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		if errors.Is(err, pgx.ErrNoRows) {
			apiRequest.Error(http.StatusNotFound, "portal not found")
			return
		}

		apiRequest.DatabaseError()
		return
	}

	apiRequest.Success(http.StatusOK, gin.H{"portal": portal})
}
