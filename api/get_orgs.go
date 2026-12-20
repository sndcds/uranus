package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
)

// GetOrgs searches for organizations by name or contact email.
//
// Purpose:
//   - Requires a non-empty search parameter.
//   - Searches organization names when the search term is not an email address.
//   - Searches contact email addresses when the search term contains "@".
//   - Performs case-insensitive partial matching.
//   - Returns Not Found if no organizations match the search term.
//
// TODO:
//   - Rename function!
//   - Add additional filter options, such as latitude, longitude, and radius.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetOrgs(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get organizations")
	ctx := gc.Request.Context()

	type OrganizationResult struct {
		Uuid         string  `json:"uuid"`
		Name         *string `json:"name"`
		City         *string `json:"city"`
		Country      *string `json:"country"`
		ContactEmail *string `json:"contact_email"`
	}

	searchStr := strings.TrimSpace(gc.Query("search"))
	if len(searchStr) < 1 {
		apiRequest.Required("parameter search is required")
		return
	}
	apiRequest.SetMeta("search", searchStr)
	var isEmail = strings.Contains(searchStr, "@")

	var query string
	if isEmail {
		query = fmt.Sprintf(`
			SELECT uuid, name, city, country, contact_email
			FROM %s.organization
			WHERE contact_email ILIKE $1`,
			h.DbSchema)
	} else {
		query = fmt.Sprintf(`
			SELECT uuid, name, city, country, contact_email
			FROM %s.organization
			WHERE name ILIKE $1`,
			h.DbSchema)
	}

	searchPattern := "%" + searchStr + "%"
	rows, err := h.DbPool.Query(ctx, query, searchPattern)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	var organizations []OrganizationResult
	for rows.Next() {
		var o OrganizationResult
		err := rows.Scan(&o.Uuid, &o.Name, &o.City, &o.Country, &o.ContactEmail)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}
		organizations = append(organizations, o)
	}
	if len(organizations) == 0 {
		apiRequest.NotFound("no organizations found")
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"organizations":      organizations,
			"organization_count": len(organizations),
		},
	)
}
