package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	uuid7_utils "github.com/sndcds/uranus-utils/uuid"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// GetEvent returns an event using its event or date identifier.
//
// Purpose:
//   - Loads the requested event in the specified language.
//   - Includes user-specific information when available.
//   - Records the event access for analytics.
//   - Returns the event together with the selected language.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEvent(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-event")

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	lang := gc.DefaultQuery("lang", "en")

	event, err := h.LoadEventByDateIdentifier(
		gc.Request.Context(),
		eventUuid,
		"",
		h.userUuid(gc),
		lang,
	)
	if err != nil {
		writeEventError(apiRequest, err)
		return
	}

	h.RecordEventAccess(gc, *event, eventUuid, "", lang)

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"event": event,
			"lang":  lang,
		},
	)
}

// GetEventByDate returns an event with a specific or automatically selected
// event date.
//
// Purpose:
//   - Resolves the event and date identifiers from the request parameters.
//   - Loads the requested event date or selects the next upcoming date if no
//     date is specified.
//   - Includes user-specific information when available.
//   - Records the event access for analytics.
//   - Returns the number of available event dates as response metadata.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetEventByDate(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-event-by-date")

	queryParams, ok := h.ResolveEventDateQueryParams(gc, apiRequest)
	if !ok {
		return
	}

	// DateUuid may be empty when the identifier does not exist.
	// LoadEventByDateIdentifier will then select the next upcoming date.
	event, err := h.LoadEventByDateIdentifier(
		gc.Request.Context(),
		queryParams.EventUuid,
		queryParams.DateUuid,
		h.userUuid(gc),
		queryParams.Lang,
	)
	if err != nil {
		writeEventError(apiRequest, err)
		return
	}

	selectedDateUuid := ""
	if event.Date != nil {
		selectedDateUuid = event.Date.Uuid
	}
	h.RecordEventAccess(
		gc,
		*event,
		queryParams.EventUuid,
		selectedDateUuid,
		queryParams.Lang,
	)

	eventDateCount := len(event.FurtherDates)
	if event.Date != nil {
		eventDateCount++
	}

	apiRequest.SetMeta("event_date_count", eventDateCount)

	apiRequest.Success(
		http.StatusOK,
		gin.H{
			"event": event,
			"lang":  queryParams.Lang,
		},
	)
}

func (h *ApiHandler) LoadEventByDateIdentifier(
	ctx context.Context,
	eventUuid string,
	dateUuid string,
	userUuid string,
	lang string,
) (*model.EventDetails, error) {

	var event model.EventDetails
	var selectedDate *model.EventDate
	var furtherDates []model.EventDate

	// Resolve allowed statuses

	usedStatuses := model.EventPublicReleaseStatuses

	if len(userUuid) > 0 {
		permissions, err := h.GetUserEventOrganizerPermissions(ctx, userUuid, eventUuid)
		if err != nil {
			return nil, err
		}

		if permissions.HasAny(
			app.UserPermEditEvent |
				app.UserPermDeleteEvent |
				app.UserPermReleaseEvent |
				app.UserPermViewEventInsights,
		) {
			usedStatuses = model.EventAdminReleaseStatuses
		}
	}

	//--------------------------------------------------------------------------
	// 	Load event (main query)
	//--------------------------------------------------------------------------

	eventRows, err := h.DbPool.Query(
		ctx,
		app.UranusInstance.SqlGetEvent,
		eventUuid,
		lang,
		usedStatuses,
	)
	if err != nil {
		return nil, fmt.Errorf("query event %q: %w", eventUuid, err)
	}
	defer eventRows.Close()
	if !eventRows.Next() {
		if err := eventRows.Err(); err != nil {
			return nil, fmt.Errorf("read event %q: %w", eventUuid, err)
		}
		return nil, app.ErrEventNotFound
	}

	var (
		imagesJSON     []byte
		orgLogosJSON   []byte
		eventTypesJSON []byte
		eventLinksJSON []byte
	)

	err = eventRows.Scan(
		&event.Uuid,
		&event.ReleaseStatus,
		&event.ContentLanguage,
		&event.Title,
		&event.Subtitle,
		&event.Description,
		&event.Summary,
		&event.SourceUrl,
		&event.ParticipationInfo,
		&event.OnlineLink,
		&event.RegistrationLink,
		&event.RegistrationEmail,
		&event.RegistrationPhone,
		&event.RegistrationDeadline,
		&event.MeetingPoint,
		&event.Languages,
		&event.Tags,
		&event.MaxAttendees,
		&event.MinAge,
		&event.MaxAge,
		&event.Currency,
		&event.PriceType,
		&event.MinPrice,
		&event.MaxPrice,
		&event.TicketFlags,
		&event.TicketLink,
		&event.VisitorInfoFlags,
		&event.OrgUuid,
		&event.OrgName,
		&event.OrgWebLink,
		&orgLogosJSON,
		&imagesJSON,
		&eventTypesJSON,
		&eventLinksJSON,
		&event.LogoMode,
	)

	if err != nil {
		return nil, fmt.Errorf("scan event %q: %w", eventUuid, err)
	}

	//--------------------------------------------------------------------------
	//	Cleanup ticket flags
	//--------------------------------------------------------------------------

	var allowedTicketFlags = map[string]struct{}{
		"advance_ticket":          {},
		"presale_fee_applies":     {},
		"on_site_ticket_sales":    {},
		"reduced_price_available": {},
	}

	event.TicketFlags = app.FilterStrings(event.TicketFlags, allowedTicketFlags)

	//--------------------------------------------------------------------------
	//	Unmarshal JSON fields
	//--------------------------------------------------------------------------

	if err := unmarshalJSONField(
		orgLogosJSON,
		&event.OrgLogos,
		"organization logos",
	); err != nil {
		return nil, err
	}

	if err := unmarshalJSONField(
		imagesJSON,
		&event.Images,
		"event images",
	); err != nil {
		return nil, err
	}

	if err := unmarshalJSONField(
		eventTypesJSON,
		&event.EventTypes,
		"event types",
	); err != nil {
		return nil, err
	}

	if err := unmarshalJSONField(
		eventLinksJSON,
		&event.EventLinks,
		"event links",
	); err != nil {
		return nil, err
	}

	//--------------------------------------------------------------------------
	// 	Load event dates
	//--------------------------------------------------------------------------

	dateRows, err := h.DbPool.Query(ctx,
		app.UranusInstance.SqlGetEventDates,
		eventUuid,
	)
	if err != nil {
		return nil, err
	}
	defer dateRows.Close()

	for dateRows.Next() {
		var date model.EventDate
		var venueLogos []byte

		err := dateRows.Scan(
			&date.Uuid,
			&date.EventUuid,
			&date.EventReleaseStatus,
			&date.StartDate,
			&date.StartTime,
			&date.EndDate,
			&date.EndTime,
			&date.EntryTime,
			&date.Duration,
			&date.AllDay,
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
			&date.VenueWebLink,
			&date.VenueSlug,
			&venueLogos,
			&date.SpaceUuid,
			&date.SpaceName,
			&date.TotalCapacity,
			&date.SeatingCapacity,
			&date.BuildingLevel,
			&date.SpaceWebLink,
			&date.AccessibilityFlags,
			&date.AccessibilitySummary,
			&date.AccessibilityInfo,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"scan event date for event %q: %w",
				eventUuid,
				err,
			)
		}

		if err := unmarshalJSONField(
			venueLogos,
			&date.VenueLogos,
			"venue logos",
		); err != nil {
			return nil, err
		}

		if date.AccessibilityFlags != nil {
			mask, err := strconv.ParseInt(
				*date.AccessibilityFlags,
				10,
				64,
			)
			if err != nil {
				return nil, fmt.Errorf(
					"parse accessibility flags for date %q: %w",
					date.Uuid,
					err,
				)
			}
			date.AccessibilityLabels =
				h.Accessibility.LabelsForMask(mask, lang)
		}

		date.Slug = BuildDateSlug(date.StartDate, date.StartTime)

		//--------------------------------------------------------------------------
		// 	Split selected vs others
		//--------------------------------------------------------------------------

		if date.Uuid == dateUuid {
			selected := date
			selectedDate = &selected
		} else {
			furtherDates = append(furtherDates, date)
		}
	}

	if err := dateRows.Err(); err != nil {
		return nil, fmt.Errorf(
			"read event dates for event %q: %w",
			eventUuid,
			err,
		)
	}

	// When no date is requested, select the nearest upcoming date and remove
	// it from further dates.

	dateWasRequested := dateUuid != ""
	dateWasFound := selectedDate != nil
	if selectedDate == nil && len(furtherDates) > 0 {
		selectedIndex := findNextEventDate(furtherDates)
		if selectedIndex >= 0 {
			chosenDate := furtherDates[selectedIndex]
			selectedDate = &chosenDate
			furtherDates = append(
				furtherDates[:selectedIndex],
				furtherDates[selectedIndex+1:]...,
			)
		}
	}
	event.Date = selectedDate
	event.FurtherDates = furtherDates
	// True only if the originally requested date was found.
	event.DateMatch = dateWasRequested && dateWasFound

	return &event, nil
}

func (h *ApiHandler) RecordEventAccess(
	gc *gin.Context,
	event model.EventDetails,
	eventUuid string,
	dateUuid string,
	lang string,
) {
	subUuid := dateUuid

	// If no specific date was requested, use the selected date.
	if subUuid == "" && event.Date != nil {
		subUuid = event.Date.Uuid
	}

	err := h.RecordEntryAccess(
		gc,
		"event",
		eventUuid,
		subUuid,
		lang,
	)

	if err != nil {
		// TODO: Replace with application logger.
		fmt.Printf("Failed to record event access: %v\n", err)
	} else {
		fmt.Printf(
			"Recorded event access: event=%s date=%s lang=%s\n",
			eventUuid,
			subUuid,
			lang,
		)
	}
}

func writeEventError(
	apiRequest *api_utils.Request,
	err error,
) {
	switch {
	case errors.Is(err, app.ErrEventNotFound),
		errors.Is(err, app.ErrEventDateNotFound):
		apiRequest.Error(http.StatusNotFound, err.Error())
	case errors.Is(err, app.ErrForbidden),
		errors.Is(err, app.ErrPermissionDenied):
		apiRequest.Error(http.StatusForbidden, err.Error())
	default:
		debugf("%s: %v", apiRequest.ResponseType, err)
		apiRequest.Error(
			http.StatusInternalServerError,
			"internal server error",
		)
	}
}

func unmarshalJSONField(
	data []byte,
	target any,
	field string,
) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode %s: %w", field, err)
	}
	return nil
}

func findNextEventDate(dates []model.EventDate) int {
	if len(dates) == 0 {
		return -1
	}

	today := time.Now().
		In(time.Local).
		Format("2006-01-02")

	for i := range dates {
		if dates[i].StartDate >= today {
			return i
		}
	}

	// No upcoming date: use the last date.
	return len(dates) - 1
}

// ResolveEventDateQueryParams reads the required event UUID and date identifier
// from the request, determines the requested language, and stores request
// metadata for the API response. If the date identifier is a valid UUID, it
// is used directly. Otherwise, the identifier is treated as a date slug and
// resolved to an event-date UUID. If the slug does not match an existing date,
// the function returns a valid request with an empty DateUuid so the caller
// can select a fallback date, such as the next upcoming event date. For
// missing parameters or unexpected errors, it returns false and writes an
// appropriate error response when necessary.
func (h *ApiHandler) ResolveEventDateQueryParams(
	gc *gin.Context,
	apiRequest *api_utils.Request,
) (*model.EventDateQueryParams, bool) {
	ctx := gc.Request.Context()

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return nil, false
	}

	dateIdentifier, ok := apiRequest.RequiredParam(gc, "dateIdentifier")
	if !ok {
		return nil, false
	}

	lang := gc.DefaultQuery("lang", "en")

	queryParams := &model.EventDateQueryParams{
		Lang:      lang,
		EventUuid: eventUuid,
		DateUuid:  "",
	}

	apiRequest.SetMeta("event_uuid", eventUuid)
	apiRequest.SetMeta("date_identifier", dateIdentifier)
	apiRequest.SetMeta("lang", lang)

	// The identifier is already a Uuid.
	if uuid7_utils.IsValidUuidv7(dateIdentifier) {
		queryParams.DateUuid = dateIdentifier
		return queryParams, true
	}

	// Try to resolve a date slug.
	dateUuid, err := h.ResolveEventDateUuidFromSlug(
		ctx,
		eventUuid,
		dateIdentifier,
	)

	switch {
	case err == nil:
		queryParams.DateUuid = dateUuid
		return queryParams, true

	case errors.Is(err, app.ErrEventDateNotFound):
		// Unknown slug: use the fallback date.
		queryParams.DateUuid = ""
		return queryParams, true

	default:
		debugf(
			"resolve event date %q for event %q: %v",
			dateIdentifier,
			eventUuid,
			err,
		)

		apiRequest.Error(
			http.StatusInternalServerError,
			"internal server error",
		)
		return nil, false
	}
}

func (h *ApiHandler) ResolveEventDateUuidFromSlug(
	ctx context.Context,
	eventUuid string,
	slug string,
) (string, error) {
	// Slug format: YYYYMMDDHHMM
	if len(slug) != 12 {
		return "", app.ErrEventDateNotFound
	}

	for _, r := range slug {
		if r < '0' || r > '9' {
			return "", app.ErrEventDateNotFound
		}
	}

	date := fmt.Sprintf(
		"%s-%s-%s",
		slug[0:4],
		slug[4:6],
		slug[6:8],
	)

	startTime := fmt.Sprintf(
		"%s:%s",
		slug[8:10],
		slug[10:12],
	)

	var dateUuid string

	err := h.DbPool.QueryRow(
		ctx,
		app.UranusInstance.SqlResolveEventDateUuidFromSlug,
		eventUuid,
		date,
		startTime,
	).Scan(&dateUuid)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", app.ErrEventDateNotFound
	}

	if err != nil {
		return "", fmt.Errorf(
			"resolve event date slug %q: %w",
			slug,
			err,
		)
	}

	return dateUuid, nil
}
