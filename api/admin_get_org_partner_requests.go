package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// TODO: Docs

func (h *ApiHandler) AdminGetOrgPartnerRequest(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org-partner-requests")
	ctx := gc.Request.Context()

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok { return }

	rows, err := h.DbPool.Query(ctx, app.UranusInstance.SqlAdminGetOrgPartnerRequests, orgUuid)
	if err != nil {
		debugf(err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	type Response struct {
		Partners []model.OrgPartnerRequestItem `json:"partner_requests"`
	}

	var result Response

	for rows.Next() {
		var p model.OrgPartnerRequestItem

		if err := rows.Scan(
			&p.OrgUuid,
			&p.OrgName,
			&p.CreatedAt,
			&p.Message,
			&p.Direction,
			&p.Status,
		); err != nil {
			debugf(err.Error())
			apiRequest.InternalServerError()
			return
		}

		result.Partners = append(result.Partners, p)
	}

	apiRequest.Success(http.StatusOK, result)
}
