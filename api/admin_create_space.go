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

// Purpose: Creates a space belonging to the specified venue.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires UserPermAddSpace for the specified organization.

func (h *ApiHandler) AdminCreateSpace(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-create-space")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	type Payload struct {
		OrgUuid   string `json:"org_uuid" binding:"required"`
		VenueUuid string `json:"venue_uuid" binding:"required"`
		SpaceName string `json:"space_name" binding:"required"`
	}
	payload, ok := api_utils.DecodeJSONBody[Payload](gc, apiRequest)
	if !ok {
		apiRequest.PayloadError()
		return
	}

	apiRequest.SetMeta("org_uuid", payload.OrgUuid)
	apiRequest.SetMeta("venue_uuid", payload.VenueUuid)

	spaceName := strings.TrimSpace(payload.SpaceName)
	if spaceName == "" {
		apiRequest.Error(http.StatusBadRequest, "space_name cannot be empty")
		return
	}

	apiRequest.SetMeta("space_name", spaceName)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, payload.OrgUuid, app.UserPermAddSpace)
		if txErr != nil {
			return txErr
		}

		spaceUuid, err := uuid7_utils.Uuidv7String()
		apiRequest.SetMeta("space_uuid", spaceUuid)
		query := fmt.Sprintf(`
			INSERT INTO %s.space (created_by, uuid, venue_uuid, name)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4)`,
			h.DbSchema)
		_, err = tx.Exec(ctx, query, userUuid, spaceUuid, payload.VenueUuid,
			spaceName)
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

	apiRequest.SuccessNoData(http.StatusCreated, "space successfully created")
}
