package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// TODO: Docs

func (h *ApiHandler) AdminUpdateOrgPartnerGrants(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-org-partner-list")
	ctx := gc.Request.Context()

	// TODO: Check permissions: canEditPartnerRights

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok { return }

	partnerUuid, ok := apiRequest.RequiredParam(gc, "partnerUuid")
	if !ok { return }

	type Payload struct {
		CanChooseVenue    bool `json:"can_choose_venue"`
		CanChoosePartner  bool `json:"can_choose_partner"`
		CanChoosePromoter bool `json:"can_choose_promoter"`
		CanSeeInsights    bool `json:"can_see_insights"`
	}
	var payload Payload

	if err := gc.ShouldBindJSON(&payload); err != nil {
		apiRequest.InvalidJSONInput()
		return
	}

	var permissions app.Permissions = 0
	if payload.CanChooseVenue {
		permissions |= app.OrgPermChooseVenue
	}
	if payload.CanChoosePartner {
		permissions |= app.OrgPermChoosePartner
	}
	if payload.CanChoosePromoter {
		permissions |= app.OrgPermChoosePromoter
	}
	if payload.CanSeeInsights {
		permissions |= app.OrgPermSeeInsights
	}

	query := fmt.Sprintf(`
		UPDATE %s.organization_access_grants
		SET permissions = $3
		WHERE src_org_uuid = $1 AND dst_org_uuid = $2`,
		h.DbSchema)
	_, err := h.DbPool.Exec(ctx, query, orgUuid, partnerUuid, permissions)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "")
}
