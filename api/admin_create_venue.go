package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus-utils/uuid"
	"github.com/sndcds/uranus/app"
)

// Purpose: Creates a venue belonging to the specified organization.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires UserPermAddVenue for the specified organization.

func (h *ApiHandler) AdminCreateVenue(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-create-venue")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	type IncomingPayload struct {
		OrgUuid   string `json:"org_uuid" binding:"required"`
		VenueName string `json:"venue_name" binding:"required"`
		Scope     string `json:"scope" binding:"required"`
	}
	payload, ok := api_utils.DecodeJSONBody[IncomingPayload](gc, apiRequest)
	if !ok {
		apiRequest.InvalidJSONInput()
		return
	}

	venueName := strings.TrimSpace(payload.VenueName)
	if venueName == "" {
		apiRequest.Error(http.StatusBadRequest, "venue_name cannot be empty")
		return
	}

	scope := strings.TrimSpace(payload.Scope)
	if scope == "" {
		apiRequest.Error(http.StatusBadRequest, "scope cannot be empty")
		return
	}

	apiRequest.SetMeta("org_uuid", payload.OrgUuid)
	apiRequest.SetMeta("venue_name", venueName)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, payload.OrgUuid, app.UserPermAddVenue)
		if txErr != nil {
			return txErr
		}

		venueUuid, err := uuid7_utils.Uuidv7String()
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to generate uuid: %v", err),
			}
		}

		query := fmt.Sprintf(`
			INSERT INTO %s.venue (uuid, created_by, org_uuid, name, scope)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5)`,
			h.DbSchema)
		_, err = tx.Exec(ctx, query, venueUuid, userUuid, payload.OrgUuid, venueName, scope)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  errors.New("Internal server error"),
			}
		}
		apiRequest.SetMeta("venue_uuid", venueUuid)
		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SuccessNoData(http.StatusCreated, "venue successfully created")
}
