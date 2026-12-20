package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// Purpose: Retrieves the complete administrative details of the specified event,
// including its event types, images, links, and dates.
// Supports language selection through the lang query parameter.
// Loads the event and all related data within a single database transaction.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires an authenticated user.
//   - Requires either UserPermEditEvent or UserPermViewEventInsights
//     for the organization associated with the event.
//   - Access is enforced by SqlAdminGetEvent.

func (h *ApiHandler) AdminGetEvent(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-event")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	lang := gc.DefaultQuery("lang", "en")
	apiRequest.SetMeta("lang", lang)

	var event model.AdminEvent

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		var err error

		event, err = h.loadAdminEventTx(ctx, tx, eventUuid, lang, userUuid)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &ApiTxError{
					Code: http.StatusNotFound,
					Err:  fmt.Errorf("event not found"),
				}
			}

			debugf("%s, %v", apiRequest.ResponseType, err.Error())
			return TxInternalError(err)
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Message)
		return
	}

	apiRequest.Success(
		http.StatusOK,
		gin.H{"event": event})
}

// Purpose: Loads the complete administrative event data and its related records
// using the supplied database transaction.
// Retrieves the event's basic details, types, images, links, and dates.
// Returns an error if any query or row scan fails, preventing incomplete event
// data from being returned.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Requires either UserPermEditEvent or UserPermViewEventInsights
//     for the organization associated with the event.
//   - Access is enforced by SqlAdminGetEvent.

func (h *ApiHandler) loadAdminEventTx(
	ctx context.Context,
	tx pgx.Tx,
	eventUuid, lang, userUuid string,
) (model.AdminEvent, error) {
	var event model.AdminEvent

	permission := app.UserPermEditEvent | app.UserPermViewEventInsights

	// Basic Event
	row := tx.QueryRow(
		ctx,
		app.UranusInstance.SqlAdminGetEvent,
		eventUuid,
		lang,
		userUuid,
		permission,
	)

	err := row.Scan(
		&event.Uuid,
		&event.ExternalId,
		&event.SourceLink,
		&event.ReleaseStatus,
		&event.ReleaseDate,
		&event.Categories,
		&event.ContentLanguage,
		&event.OrgUuid,
		&event.OrgName,
		&event.Title,
		&event.Subtitle,
		&event.Description,
		&event.Summary,
		&event.Tags,
		&event.OccasionType,
		&event.VenueUuid,
		&event.VenueName,
		&event.VenueStreet,
		&event.VenueHouseNumber,
		&event.VenuePostalCode,
		&event.VenueCity,
		&event.VenueCountry,
		&event.VenueState,
		&event.VenueLon,
		&event.VenueLat,
		&event.SpaceUuid,
		&event.SpaceName,
		&event.SpaceTotalCapacity,
		&event.SpaceSeatingCapacity,
		&event.SpaceBuildingLevel,
		&event.OnlineLink,
		&event.RegistrationLink,
		&event.RegistrationEmail,
		&event.RegistrationPhone,
		&event.RegistrationDeadline,
		&event.MeetingPoint,
		&event.Languages,
		&event.ParticipationInfo,
		&event.MinAge,
		&event.MaxAge,
		&event.MaxAttendees,
		&event.PriceType,
		&event.MinPrice,
		&event.MaxPrice,
		&event.TicketFlags,
		&event.TicketLink,
		&event.Currency,
		&event.CurrencyName,
		&event.VisitorInfoFlags,
		&event.Custom,
		&event.Style,
		&event.LogoMode,
		&event.CanRelease,
	)

	if err != nil {
		return event, fmt.Errorf("event: %w", err)
	}

	// Event Types
	err = func() error {
		rows, err := tx.Query(
			ctx,
			app.UranusInstance.SqlAdminGetEventTypes,
			eventUuid,
			lang,
		)
		if err != nil {
			return fmt.Errorf("event relations: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var et model.EventType

			if err := rows.Scan(
				&et.Type,
				&et.TypeName,
				&et.Genre,
				&et.GenreName,
			); err != nil {
				return fmt.Errorf("event types: %w", err)
			}

			event.EventTypes = append(event.EventTypes, et)
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("event types: %w", err)
		}

		return nil
	}()
	if err != nil {
		return event, err
	}

	// Event Images
	err = func() error {
		rows, err := tx.Query(
			ctx,
			app.UranusInstance.SqlAdminGetEventImages,
			eventUuid,
		)
		if err != nil {
			return fmt.Errorf("event relations: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var img model.Image

			if err := rows.Scan(
				&img.Uuid,
				&img.Identifier,
				&img.FocusX,
				&img.FocusY,
				&img.Alt,
				&img.Copyright,
				&img.Creator,
				&img.License,
				&img.Width,
				&img.Height,
			); err != nil {
				return fmt.Errorf("event images: %w", err)
			}

			img.Url = ImageUrl(img.Uuid)
			event.Images = append(event.Images, img)
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("event images: %w", err)
		}

		return nil
	}()
	if err != nil {
		return event, err
	}

	// Event Links
	err = func() error {
		rows, err := tx.Query(
			ctx,
			app.UranusInstance.SqlAdminGetEventLinks,
			eventUuid,
		)
		if err != nil {
			return fmt.Errorf("event relations: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var link model.WebLink

			if err := rows.Scan(
				&link.Label,
				&link.Type,
				&link.Url,
			); err != nil {
				return fmt.Errorf("event links: %w", err)
			}

			event.EventLinks = append(event.EventLinks, link)
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("event links: %w", err)
		}

		return nil
	}()
	if err != nil {
		return event, err
	}

	// Event Dates
	err = func() error {
		rows, err := tx.Query(
			ctx,
			app.UranusInstance.SqlAdminGetEventDates,
			eventUuid,
		)
		if err != nil {
			return fmt.Errorf("event relations: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var date model.AdminEventDate

			err := rows.Scan(
				&date.Uuid,
				&date.EventUuid,
				&date.ReleaseStatus,
				&date.StartDate,
				&date.StartTime,
				&date.EndDate,
				&date.EndTime,
				&date.EntryTime,
				&date.Duration,
				&date.AllDay,
				&date.AccessibilityInfo,
				&date.VenueUuid,
				&date.VenueName,
				&date.VenueStreet,
				&date.VenueHouseNumber,
				&date.VenuePostalCode,
				&date.VenueCity,
				&date.VenueCountry,
				&date.VenueState,
				&date.VenueLon,
				&date.VenueLat,
				&date.VenueLink,
				&date.SpaceUuid,
				&date.SpaceName,
				&date.SpaceTotalCapacity,
				&date.SpaceSeatingCapacity,
				&date.SpaceBuildingLevel,
				&date.SpaceLink,
			)

			if err != nil {
				return fmt.Errorf("event dates: %w", err)
			}

			event.EventDates = append(event.EventDates, date)
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("event dates: %w", err)
		}

		return nil
	}()
	if err != nil {
		return event, err
	}

	return event, nil
}
