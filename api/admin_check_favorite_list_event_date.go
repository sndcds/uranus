package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Checks whether an event date is included in a specified favorite list.

// Status: Inactive
// Tested: Not yet
// Permission checks: Requires the authenticated user to have UserPermAddToFavoriteList
// for the specified organization. Enforced by CheckAllOrgPermissionsTx.

// TODO: Verify whether EventUuid is needed; it is currently not used in the SQL query.

func (h *ApiHandler) AdminCheckFavoriteListEventDate(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-check-favorite-list-event-date")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	type Payload struct {
		OrgUuid          string  `json:"org_uuid" binding:"required"`
		FavoriteListUuid string  `json:"favorite_list_uuid" binding:"required"`
		EventUuid        string  `json:"event_uuid" binding:"required"`
		EventDateUuid    *string `json:"event_date_uuid"`
	}

	payload, ok := api_utils.DecodeJSONBody[Payload](gc, apiRequest)
	if !ok {
		apiRequest.PayloadError()
		return
	}

	var favoriteStatus bool

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, payload.OrgUuid, app.UserPermAddToFavoriteList)
		if txErr != nil {
			return txErr
		}

		query := fmt.Sprintf(`
			SELECT EXISTS (
				SELECT 1
				FROM %s.favorite
				WHERE list_uuid = $1::uuid
					AND context = $2
					AND context_uuid = $3::uuid
			)`,
			h.DbSchema)

		err := tx.QueryRow(
			ctx,
			query,
			payload.FavoriteListUuid,
			"event-date",
			payload.EventDateUuid,
		).Scan(&favoriteStatus)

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

	apiRequest.SetMeta("favorite_status", favoriteStatus)
	apiRequest.SuccessNoData(
		http.StatusOK,
		"favorite status successfully loaded")
}
