package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// TODO: Docs

func (h *ApiHandler) AdminUpdateSpaceFields(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-update-space-fields")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	spaceUuid := gc.Param("spaceUuid")
	if spaceUuid == "" {
		apiRequest.Required("spaceUuid is required")
		return
	}
	apiRequest.SetMeta("space_uuid", spaceUuid)

	var payload struct {
		Name                 NullableField[string]  `json:"name"`
		Description          NullableField[string]  `json:"description"`
		TotalCapacity        NullableField[int]     `json:"total_capacity"`
		SeatingCapacity      NullableField[int]     `json:"seating_capacity"`
		SpaceType            NullableField[string]  `json:"space_type"`
		BuildingLevel        NullableField[int]     `json:"building_level"`
		WebLink              NullableField[string]  `json:"web_link"`
		AccessibilitySummary NullableField[string]  `json:"accessibility_summary"`
		AccessibilityFlags   NullableField[string]  `json:"accessibility_flags"`
		AreaSqm              NullableField[float64] `json:"area_sqm"`
	}

	if err := gc.ShouldBindJSON(&payload); err != nil {
		apiRequest.PayloadError()
		return
	}

	setClauses := []string{}
	args := []interface{}{}
	argPos := 1

	argPos = addUpdateClauseNullable("name", payload.Name, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("description", payload.Description, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("total_capacity", payload.TotalCapacity, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("seating_capacity", payload.SeatingCapacity, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("space_type", payload.SpaceType, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("building_level", payload.BuildingLevel, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("web_link", payload.WebLink, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("accessibility_summary", payload.AccessibilitySummary, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("accessibility_flags", payload.AccessibilityFlags, &setClauses, &args, argPos)
	argPos = addUpdateClauseNullable("area_sqm", payload.AreaSqm, &setClauses, &args, argPos)

	if len(setClauses) == 0 {
		apiRequest.SuccessNoData(http.StatusOK, "no fields updated")
		return
	}
	apiRequest.SetMeta("field_count", len(setClauses))

	query := fmt.Sprintf(`UPDATE %s.space SET %s WHERE uuid = $%d::uuid`,
		h.DbSchema,
		strings.Join(setClauses, ", "),
		argPos, // Last placeholder is for WHERE id
	)

	args = append(args, spaceUuid) // spaceUuid is the last parameter

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {

		// Check user permission
		orgUuid, err := h.GetOrgUuidBySpaceUuidTx(gc, tx, spaceUuid)
		if err != nil {
			return TxInternalError(err)
		}
		txErr := h.CheckOrgPermissionTx(gc, tx, userUuid, orgUuid, app.UserPermEditSpace)
		if txErr != nil {
			return txErr
		}

		res, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to update space: %v", err),
			}
		}

		if res.RowsAffected() == 0 {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  fmt.Errorf("space not found"),
			}
		}

		err = RefreshEventProjections(ctx, tx, "space", []string{spaceUuid})
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("refresh projection tables failed"),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Message)
		return
	}

	apiRequest.SuccessNoData(http.StatusOK, "space fields updated")
}
