package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus-utils/uuid"
	"github.com/sndcds/uranus/app"
)

// TODO: Docs

func (h *ApiHandler) AdminInitialEvent(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-initial-venue")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	type Payload struct {
		OrgUuid    string `json:"org_uuid" binding:"required"`
		EventTitle string `json:"event_title" binding:"required"`
	}
	payload, ok := api_utils.DecodeJSONBody[Payload](gc, apiRequest)
	if !ok {
		apiRequest.PayloadError()
		return
	}

	eventTitle := strings.TrimSpace(payload.EventTitle)
	if eventTitle == "" {
		apiRequest.Error(http.StatusBadRequest, "event_title cannot be empty")
		return
	}

	apiRequest.SetMeta("org_uuid", payload.OrgUuid)
	apiRequest.SetMeta("event_title", eventTitle)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckAllOrgPermissionsTx(gc, tx, userUuid, payload.OrgUuid, app.UserPermAddEvent)
		if txErr != nil {
			return txErr
		}

		query := fmt.Sprintf(
			`INSERT INTO %s.event (uuid, org_uuid, title, created_by) VALUES ($1::uuid, $2::uuid, $3, $4::uuid)`,
			h.DbSchema)
		eventUuid, err := uuid7_utils.Uuidv7String()
		_, err = tx.Exec(ctx, query, eventUuid, payload.OrgUuid, eventTitle, userUuid)
		if err != nil {
			debugf(err.Error())
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  errors.New("Internal server error"),
			}
		}
		apiRequest.SetMeta("event_uuid", eventUuid)
		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SuccessNoData(http.StatusCreated, "event successfully created")
}
