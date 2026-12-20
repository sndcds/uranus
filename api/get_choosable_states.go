package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
)

// GetChoosableStates returns the available states for a country.
//
// Purpose:
//   - Accepts a country code through the country query parameter.
//   - Returns states ordered alphabetically by name.
//   - Includes the country code and number of returned states in the response.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableStates(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-states")
	ctx := gc.Request.Context()

	countryCode, ok := apiRequest.RequiredQuery(gc, "country")
	if !ok {
		return
	}

	query := fmt.Sprintf(`
		SELECT code, name
		FROM %s.state
		WHERE country = $1
		ORDER BY name`,
		h.DbSchema,
	)

	rows, err := h.DbPool.Query(ctx, query, countryCode)
	if err != nil {
		apiRequest.DatabaseError()
		return
	}
	defer rows.Close()

	type State struct {
		Code *string `json:"code"`
		Name *string `json:"name"`
	}

	var states []State

	for rows.Next() {
		var state State
		err := rows.Scan(&state.Code, &state.Name)
		if err != nil {
			apiRequest.DatabaseError()
			return
		}
		states = append(states, state)
	}

	if err := rows.Err(); err != nil {
		apiRequest.DatabaseError()
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"country":     countryCode,
			"states":      states,
			"state_count": len(states),
		},
	)
}
