package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// TODO: Docs

func (h *ApiHandler) AdminUpsertEventDate(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-upsert-event-date")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	var req model.EventDatePayload
	if err := gc.ShouldBindJSON(&req); err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	eventDateUuid := gc.Param("dateUuid")
	newEventDateUuid := ""

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {

		if eventDateUuid == "" {
			// Insert
			// Check permissions, we need an 'organizationId' first
			orgUuid, err := h.GetOrgUuidByEventUuidTx(gc, tx, eventUuid)
			if err != nil {
				return ApiErrInternal("%v", err)
			}
			if orgUuid == "" {
				return ApiErrInternal("internal organizationId failed")
			}

			permissions, err := h.GetUserOrgPermissionsTx(gc, tx, userUuid, orgUuid)
			if err != nil {
				return ApiErrInternal("%v", err)
			}
			if !permissions.HasAny(app.UserPermAddEvent | app.UserPermEditEvent) {
				return ApiErrForbidden("")
			}

			query := fmt.Sprintf(`
				INSERT INTO %s.event_date 
				(event_id, venue_id, space_id, start_date, start_time, end_date, end_time, entry_time, all_day, ticket_link, availability_status_id, accessibility_info, custom, created_by)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
				RETURNING id`,
				h.DbSchema)

			err = tx.QueryRow(ctx, query,
				eventUuid,
				req.VenueUuid,
				req.SpaceUuid,
				req.StartDate,
				req.StartTime,
				req.EndDate,
				req.EndTime,
				req.EntryTime,
				req.AllDay,
				req.TicketLink,
				req.AvailabilityStatusId,
				req.AccessibilityInfo,
				req.Custom,
				userUuid,
			).Scan(&newEventDateUuid)
			if err != nil {
				return &ApiTxError{
					Code: http.StatusInternalServerError,
					Err:  fmt.Errorf("failed to insert event date: %v", err),
				}
			}
		} else {
			// Update

			query := fmt.Sprintf(`
				UPDATE %s.event_date
				SET venue_id = $1,
					space_id = $2,
					start_date = $3,
					start_time = $4,
					end_date = $5,
					end_time = $6,
					entry_time = $7,
					all_day = $8,
					ticket_link = $9,
					availability_status_id = $10,
					accessibility_info = $11,
					custom = $12
				WHERE event_id = $13 AND id = $14
				RETURNING id`,
				h.DbSchema)

			err := tx.QueryRow(ctx, query,
				req.VenueUuid,
				req.SpaceUuid,
				req.StartDate,
				req.StartTime,
				req.EndDate,
				req.EndTime,
				req.EntryTime,
				req.AllDay,
				req.TicketLink,
				req.AvailabilityStatusId,
				req.AccessibilityInfo,
				req.Custom,
				eventUuid,
				eventDateUuid,
			).Scan(&newEventDateUuid)
			if err != nil {
				if err == pgx.ErrNoRows {
					return &ApiTxError{
						Code: http.StatusNotFound,
						Err:  fmt.Errorf("event date not found"),
					}
				}
				return ApiErrInternal("%v", err)
			}
		}

		// Refresh projections
		if err := RefreshEventProjections(ctx, tx, "event_date", []string{newEventDateUuid}); err != nil {
			return ApiErrInternal("refresh projection tables failed: %v", err)
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	action := "updated"
	if eventDateUuid == "" {
		action = "created"
	}

	apiRequest.SetMeta("event_uuid", eventUuid)
	apiRequest.SetMeta("event_date_uuid", newEventDateUuid)
	apiRequest.SetMeta("action", action)
	apiRequest.SuccessNoData(http.StatusOK, "event date upserted successfully")
}
