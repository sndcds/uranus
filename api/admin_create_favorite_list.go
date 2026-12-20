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

// Purpose: Creates a favorite list for the specified organization.

// Status: Inactive (currently not in use)
// Tested: Not verified
// Permission checks:
//   - Requires UserPermAddFavoriteList for the specified organization.
//   - Enforced by CheckAllOrgPermissionsTx within the database transaction.

// TODO:
//   - Add validation for duplicate favorite list names, if required.
//   - Consider returning the created favorite list UUID in the response.

func (h *ApiHandler) AdminCreateFavoriteList(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-create-favorite-list")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	type Payload struct {
		OrgUuid          string `json:"org_uuid" binding:"required"`
		FavoriteListName string `json:"favorite_list_name" binding:"required"`
	}
	payload, ok := api_utils.DecodeJSONBody[Payload](gc, apiRequest)
	if !ok {
		apiRequest.PayloadError()
		return
	}

	favoriteListName := strings.TrimSpace(payload.FavoriteListName)
	if favoriteListName == "" {
		apiRequest.Error(http.StatusBadRequest, "favorite_list_name cannot be empty")
		return
	}

	apiRequest.SetMeta("org_uuid", payload.OrgUuid)
	apiRequest.SetMeta("favorite_list_name", favoriteListName)

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		txErr := h.CheckOrgPermissionTx(
			gc, tx, userUuid, payload.OrgUuid, app.UserPermAddFavoriteList)
		if txErr != nil {
			return txErr
		}

		favoriteListUuid, err := uuid7_utils.Uuidv7String()
		apiRequest.SetMeta("favorite_list_uuid", favoriteListUuid)
		query := fmt.Sprintf(`
			INSERT INTO %s.favorite_list (uuid, org_uuid, created_by, name)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4)`,
			h.DbSchema)
		_, err = tx.Exec(ctx, query, favoriteListUuid, payload.OrgUuid, userUuid, favoriteListName)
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

	apiRequest.SuccessNoData(http.StatusCreated, "favorite list successfully created")
}
