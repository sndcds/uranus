package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/model"
)

type participationInfoPayload struct {
	ParticipationInfo *string              `json:"participation_info"`
	MeetingPoint      *string              `json:"meeting_point"`
	MinAge            *int                 `json:"min_age"`
	MaxAge            *int                 `json:"max_age"`
	MaxAttendees      *int                 `json:"max_attendees"`
	PriceType         model.EventPriceType `json:"price_type"`
	MinPrice          *float64             `json:"min_price"`
	MaxPrice          *float64             `json:"max_price"`
	Currency          *string              `json:"currency"`
	TicketFlags       []string             `json:"ticket_flags"`
	OccasionTypeID    *int                 `json:"occasion_type_id"`
}

// TODO: Docs

func (h *ApiHandler) AdminUpdateEventParticipationInfos(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-event-participation-infos")
	ctx := gc.Request.Context()

	eventUuid, ok := apiRequest.RequiredParam(gc, "eventUuid")
	if !ok {
		return
	}

	var payload participationInfoPayload
	if err := gc.ShouldBindJSON(&payload); err != nil {
		apiRequest.Error(http.StatusBadRequest, err.Error())
		return
	}

	// Build SQL
	setClauses := []string{}
	args := []interface{}{eventUuid}
	argIndex := 2

	setClauses = append(setClauses, fmt.Sprintf("participation_info = $%d", argIndex))
	args = append(args, payload.ParticipationInfo)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("meeting_point = $%d", argIndex))
	args = append(args, payload.MeetingPoint)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("min_age = $%d", argIndex))
	args = append(args, payload.MinAge)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("max_age = $%d", argIndex))
	args = append(args, payload.MaxAge)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("max_attendees = $%d", argIndex))
	args = append(args, payload.MaxAttendees)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("price_type = $%d", argIndex))
	args = append(args, payload.PriceType)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("min_price = $%d", argIndex))
	args = append(args, payload.MinPrice)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("max_price = $%d", argIndex))
	args = append(args, payload.MaxPrice)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("currency = $%d", argIndex))
	args = append(args, payload.Currency)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("ticket_flags = $%d", argIndex))
	args = append(args, payload.TicketFlags)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("occasion_type_id = $%d", argIndex))
	args = append(args, payload.OccasionTypeID)
	argIndex++

	if len(setClauses) == 0 {
		apiRequest.Error(http.StatusBadRequest, "no fields to update")
		return
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		query := fmt.Sprintf(`UPDATE %s.event SET %s WHERE id = $1`,
			h.DbSchema,
			strings.Join(setClauses, ", "),
		)

		res, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to update event: %v", err),
			}
		}

		if res.RowsAffected() == 0 {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  errors.New("event not found"),
			}
		}

		err = RefreshEventProjections(ctx, tx, "event", []string{eventUuid})
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("refresh projection tables failed: %v", err),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SetMeta("event_uuid", eventUuid)
	apiRequest.SetMeta("updated", setClauses)
	apiRequest.SuccessNoData(http.StatusOK, "event participation info updated successfully")
}
