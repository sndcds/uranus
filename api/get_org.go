package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// GetOrg returns an organization by its UUID.
//
// Purpose:
//   - Requires an organization UUID as a request parameter.
//   - Retrieves the organization details from the database.
//   - Includes non-null database fields in the response.
//   - Returns the organization data together with the number of returned fields.
//   - Returns Not Found if the organization does not exist.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetOrg(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-org")
	ctx := gc.Request.Context()

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	query := app.UranusInstance.SqlGetOrg
	rows, err := h.DbPool.Query(ctx, query, orgUuid)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	if !rows.Next() {
		apiRequest.NotFound("organization not found")
		return
	}

	fieldDescriptions := rows.FieldDescriptions()
	values, err := rows.Values()
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	organization := make(map[string]interface{}, len(values))
	for i, fd := range fieldDescriptions {
		if values[i] != nil {
			organization[string(fd.Name)] = values[i]
		}
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"organization": organization,
		},
	)
}
