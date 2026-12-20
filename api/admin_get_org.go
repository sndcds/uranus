package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// Purpose: Retrieves detailed information about the specified organization
// for administrative use.

// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires UserPermEditOrg for the specified organization.
//   - Enforced by CheckOrgPermissionTx within the database transaction.

func (h *ApiHandler) AdminGetOrg(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	var data map[string]interface{}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {

		txErr := h.CheckOrgPermissionTx(gc, tx, userUuid, orgUuid, app.UserPermEditOrg)
		if txErr != nil {
			return txErr
		}

		query := app.UranusInstance.SqlAdminGetOrg
		rows, err := tx.Query(ctx, query, orgUuid, userUuid)
		if err != nil {
			return TxInternalError(err)
		}
		defer rows.Close()

		if !rows.Next() {
			return &ApiTxError{
				Code: http.StatusNotFound,
				Err:  fmt.Errorf("organization not found"),
			}
		}

		fieldDescriptions := rows.FieldDescriptions()
		values, err := rows.Values()
		if err != nil {
			return TxInternalError(err)
		}

		data = make(map[string]interface{}, len(values))
		for i, fd := range fieldDescriptions {
			data[string(fd.Name)] = values[i]
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.Success(http.StatusOK, data)
}
