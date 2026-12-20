package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
)

// GetVenueUuidBySlug returns the UUID of a venue identified by its slug.
//
// Purpose:
//   - Requires a venue slug as a request parameter.
//   - Looks up the venue UUID using the supplied slug.
//   - Returns the UUID together with the requested slug.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetVenueUuidBySlug(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-venue-slug")
	ctx := gc.Request.Context()

	slug, ok := apiRequest.RequiredParam(gc, "slug")
	if !ok {
		return
	}

	query := fmt.Sprintf(
		"SELECT uuid FROM %s.venue WHERE slug = $1",
		h.DbSchema)

	var uuid *string
	err := h.DbPool.QueryRow(ctx, query, slug).Scan(&uuid)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.SetMeta("err_code", "1001")
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(http.StatusOK, gin.H{
		"uuid": uuid,
		"slug": slug,
	})
}
