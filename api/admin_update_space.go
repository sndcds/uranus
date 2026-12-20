package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

type upsertSpacePayload struct {
	SpaceUuid            *string `json:"space_uuid"`
	VenueUuid            *string `json:"venue_uuid"`
	Name                 *string `json:"name"`
	Description          *string `json:"description"`
	SpaceTypeId          *int    `json:"space_type_id"`
	BuildingLevel        *int    `json:"building_level"`
	TotalCapacity        *int    `json:"total_capacity"`
	SeatingCapacity      *int    `json:"seating_capacity"`
	WebLink              *string `json:"web_link"`
	AccessibilityFlags   *string `json:"accessibility_flags"` // Comes as string, as 64 bit int is not supported in JSON
	AccessibilitySummary *string `json:"accessibility_summary"`
}

// TODO: Docs

func (h *ApiHandler) AdminUpsertSpace(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-upsert-space")
	ctx := gc.Request.Context()

	var payload upsertSpacePayload
	if err := gc.ShouldBindJSON(&payload); err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	if payload.SpaceUuid == nil && payload.VenueUuid == nil {
		apiRequest.Error(http.StatusBadRequest, "venueId is required when creating a space")
		return
	}

	var spaceUuid string

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {

		if payload.SpaceUuid == nil {
			// Create
			err := tx.QueryRow(
				ctx,
				app.UranusInstance.SqlInsertSpace,
				payload.VenueUuid,
				payload.Name,
				payload.Description,
				payload.SpaceTypeId,
				payload.BuildingLevel,
				payload.TotalCapacity,
				payload.SeatingCapacity,
				payload.WebLink,
				payload.AccessibilityFlags,
				payload.AccessibilitySummary,
			).Scan(&spaceUuid)

			if err != nil {
				return &ApiTxError{
					Code: http.StatusBadRequest,
					Err:  fmt.Errorf("insert space failed: %w", err),
				}
			}

		} else {
			// Update
			spaceUuid = *payload.SpaceUuid

			_, err := tx.Exec(
				ctx,
				app.UranusInstance.SqlUpdateSpace,
				spaceUuid,
				payload.Name,
				payload.Description,
				payload.SpaceTypeId,
				payload.BuildingLevel,
				payload.TotalCapacity,
				payload.SeatingCapacity,
				payload.WebLink,
				payload.AccessibilityFlags,
				payload.AccessibilitySummary,
			)

			if err != nil {
				return &ApiTxError{
					Code: http.StatusInternalServerError,
					Err:  fmt.Errorf("update space failed: %w", err),
				}
			}
		}

		if err := RefreshEventProjections(ctx, tx, "space", []string{spaceUuid}); err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("refresh projection tables failed: %w", err),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SetMeta("space_uuid", spaceUuid)
	apiRequest.SuccessNoData(http.StatusOK, "space upserted successfully")
}
