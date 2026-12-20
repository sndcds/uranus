package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// Purpose: Retrieves the partner organizations and their access permissions
// for the specified organization.
// Also returns the authenticated user's permissions for managing partnership
// requests and existing partnerships.
// Includes the direction of each partnership and the permissions granted to
// each partner organization.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires an authenticated user.
//   - Retrieves the user's organization permissions through GetUserOrgPermissionsTx.
//   - Returns the user's partner-management capabilities based on the corresponding
//     permission bits.
//   - Partner grant details are retrieved through SqlAdminGetOrgPartnerList.

// TODO:
//   - Retrieve and include partner organizations logos.
//   - Check rows.Err() after iterating over the query results.
//   - Initialise result.Partners as an empty slice to ensure an empty array
//     is returned instead of null when no partners exist.

func (h *ApiHandler) AdminGetOrgPartnerGrants(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org-partner-grants")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok { return }

	type Response struct {
		CanRequestPartner        bool                       `json:"request_partner"`
		CanAnswerPartnerRequests bool                       `json:"answer_partner_requests"`
		CanEditPartnerRights     bool                       `json:"edit_partner_rights"`
		CanDeletePartnership     bool                       `json:"delete_partnership"`
		Partners                 []model.OrgPartnerListItem `json:"partner_grants"`
	}

	result := Response{
		Partners: make([]model.OrgPartnerListItem, 0),
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		orgPermissions, err := h.GetUserOrgPermissionsTx(gc, tx, userUuid, orgUuid)
		if err != nil {
			return TxInternalError(err)
		}

		result.CanRequestPartner = orgPermissions.Has(app.UserPermRequestPartner)
		result.CanAnswerPartnerRequests = orgPermissions.Has(app.UserPermAnswerPartnerRequest)
		result.CanEditPartnerRights = orgPermissions.Has(app.UserPermEditPartnerRights)
		result.CanDeletePartnership = orgPermissions.Has(app.UserPermDeletePartnership)

		rows, err := tx.Query(ctx, app.UranusInstance.SqlAdminGetOrgPartnerList, orgUuid)
		if err != nil {
			return TxInternalError(err)
		}
		defer rows.Close()

		var partnerPermissions app.Permissions

		for rows.Next() {
			var partner model.OrgPartnerListItem
			if err := rows.Scan(
				&partner.OrgUuid,
				&partner.OrgName,
				&partnerPermissions,
				&partner.Direction,
			); err != nil {
				return TxInternalError(err)
			}

			partner.CanChooseVenue = partnerPermissions.Has(app.OrgPermChooseVenue)
			partner.CanChoosePartner = partnerPermissions.Has(app.OrgPermChoosePartner)
			partner.CanChoosePromoter = partnerPermissions.Has(app.OrgPermChoosePromoter)
			partner.CanSeeInsights = partnerPermissions.Has(app.OrgPermSeeInsights)

			// TODO: Get partner logos

			result.Partners = append(result.Partners, partner)
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.Success(http.StatusOK, result)
}
