package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus-utils/uuid"
	"github.com/sndcds/uranus/app"
)

// Purpose: Creates a portal for the specified organization.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires UserPermAddPortal for the specified organization.

func (h *ApiHandler) AdminCreatePortal(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-create-portal")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	type Payload struct {
		OrgUuid    string `json:"org_uuid" binding:"required"`
		PortalName string `json:"portal_name" binding:"required"`
	}
	payload, ok := api_utils.DecodeJSONBody[Payload](gc, apiRequest)
	if !ok {
		apiRequest.PayloadError()
		return
	}

	portalName := strings.TrimSpace(payload.PortalName)
	if portalName == "" {
		apiRequest.Error(http.StatusBadRequest, "portal_name cannot be empty")
		return
	}

	apiRequest.SetMeta("org_uuid", payload.OrgUuid)
	apiRequest.SetMeta("portal_name", portalName)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, payload.OrgUuid, app.UserPermAddPortal)
		if txErr != nil {
			return txErr
		}

		portalUuid, err := uuid7_utils.Uuidv7String()
		apiRequest.SetMeta("portal_uuid", portalUuid)
		query := fmt.Sprintf(`
			INSERT INTO %s.portal (uuid, org_uuid, name)
			VALUES ($1::uuid, $2::uuid, $3)`,
			h.DbSchema)
		_, err = tx.Exec(ctx, query, portalUuid, payload.OrgUuid, portalName)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  err,
			}
		}
		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SuccessNoData(http.StatusCreated, "portal successfully created")
}
