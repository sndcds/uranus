package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
)

// GetVenueSpaceLabel returns the names of a venue and its space.
//
// Purpose:
//   - Requires a venue identifier and a space UUID.
//   - Retrieves the venue name and, when available, the associated space name.
//   - Accepts "-" as the space UUID to request a venue label without a specific space.
//   - Returns only non-null fields in the response.
//   - Returns Not Found if the venue or requested space cannot be found.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetVenueSpaceLabel(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-venue-space-label")
	ctx := gc.Request.Context()

	venueIdentifier, ok := apiRequest.RequiredParam(gc, "venueIdentifier")
	if !ok {
		return
	}

	spaceUuid, ok := apiRequest.RequiredParam(gc, "spaceUuid")
	if !ok {
		return
	}

	var spaceUuidParam *string
	if spaceUuid != "" {
		spaceUuidParam = &spaceUuid
	}

	query := fmt.Sprintf(`
		SELECT v.name AS venue_name, s.name AS space_name
		FROM %s.venue v
		LEFT JOIN %s.space s ON s.uuid = $2::uuid
		WHERE v.uuid = $1::uuid LIMIT 1`,
		h.DbSchema, h.DbSchema)

	rows, err := h.DbPool.Query(ctx, query, venueIdentifier, spaceUuidParam)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	if !rows.Next() {
		apiRequest.NotFound("venue or space not found")
		return
	}

	fieldDescriptions := rows.FieldDescriptions()
	values, err := rows.Values()
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	response := make(map[string]interface{}, len(values))
	for i, fd := range fieldDescriptions {
		if values[i] != nil {
			response[string(fd.Name)] = values[i]
		}
	}

	apiRequest.Success(http.StatusOK, response)
}
