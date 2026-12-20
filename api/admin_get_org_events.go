package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// Purpose: Retrieves the dashboard event list for the specified organization,
// including event dates, venues, spaces, categories, and event permissions.
// Supports optionally including past occurrences through the include_past
// query parameter. Returns the user's organization permissions as metadata.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires an authenticated user.
//   - Event visibility is filtered by SqlAdminGetOrgEvents using the
//     authenticated user's UUID.
//   - Organization permissions are retrieved through GetUserOrgPermissionsTx.
//   - No additional event-list permission check is performed in Go.

// TODO:
//   - Add limit and offset for pagination
//   - Add month, year, quarter

func (h *ApiHandler) AdminGetOrgEvents(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org-events")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	var events []model.AdminListEvent
	var orgPermissions app.Permissions

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		var err error

		// The dashboard can opt in to historical occurrences for its date filters.
		// Keep the upcoming/ongoing default for existing clients.
		includePast := gc.Query("include_past") == "true"
		rows, err := tx.Query(ctx, app.UranusInstance.SqlAdminGetOrgEvents, userUuid, orgUuid, includePast)
		if err != nil {
			debugf(err.Error())
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("Internal server error: %v", err),
			}
		}
		defer rows.Close()

		var eventTypesData []byte

		for rows.Next() {
			var event model.AdminListEvent
			err := rows.Scan(
				&event.Uuid,
				&event.DateUuid,
				&event.ReleaseStatus,
				&event.ReleaseDate,
				&event.Categories,
				&eventTypesData,
				&event.Title,
				&event.Subtitle,
				&event.ImageUuid,
				&event.ImageUrl,
				&event.OnlineLink,
				&event.OrgUuid,
				&event.OrgName,
				&event.OrgCity,
				&event.VenueUuid,
				&event.VenueName,
				&event.VenueCity,
				&event.SpaceUuid,
				&event.SpaceName,

				&event.StartDate,
				&event.StartTime,
				&event.EndDate,
				&event.EndTime,

				&event.CanEditEvent,
				&event.CanDeleteEvent,
				&event.CanReleaseEvent,
				&event.CanViewEventInsights,
				&event.SeriesTotal,
				&event.SeriesIndex,
				&event.UpcomingDatesCount,
				&event.NextDate,
				&event.ContentLanguage,
				&event.Languages,
				&event.DescriptionLength,
				&event.SummaryLength,
				&event.ImageCount,
				&event.TagCount,
				&event.LinkCount,
				&event.HasRegistration,
				&event.HasTicket,
				&event.TicketFlags,
				&event.PriceType,
				&event.MinPrice,
				&event.MaxPrice,
				&event.Currency,
				&event.AllDay,
			)
			if err != nil {
				return &ApiTxError{
					Code: http.StatusInternalServerError,
					Err:  fmt.Errorf("Internal server error: %v", err),
				}
			}
			if len(eventTypesData) > 0 {
				_ = json.Unmarshal(eventTypesData, &event.EventTypes)
			}
			events = append(events, event)
		}

		if err := rows.Err(); err != nil {
			return &ApiTxError{Code: http.StatusInternalServerError, Err: fmt.Errorf("read admin event list: %w", err)}
		}

		orgPermissions, err = h.GetUserOrgPermissionsTx(gc, tx, userUuid, orgUuid)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("Internal server error: %v", err),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	canAddEvent := orgPermissions.Has(app.UserPermAddEvent)

	apiRequest.SetMeta("can_add_event", canAddEvent)
	apiRequest.SetMeta("event_date_count", len(events))

	apiRequest.Success(http.StatusOK, gin.H{"events": events})
}
