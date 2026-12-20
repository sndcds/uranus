package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// TODO: Docs

// Permission note: User must be authenticated.
// The endpoint returns all data connected to the organization.
// Permission checks: Organization permission is checked before querying.
// Verified: 2026-09-09, Roald

// Todo: Define the response of this endpoint, the current version is for informative

func (h *ApiHandler) AdminGetOrgRelations(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org-relations")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok { return }

	apiRequest.SetMeta("org_uuid", orgUuid)

	var data []struct {
		TableName string          `json:"table_name"`
		Record    json.RawMessage `json:"record"`
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		// Check that the organization exists and that the user
		// has permission to access it.
		txErr := h.CheckOrgPermissionTx(
			gc,
			tx,
			userUuid,
			orgUuid,
			app.UserPermEditOrg,
		)
		if txErr != nil {
			return txErr
		}

		rows, err := tx.Query(
			ctx,
			app.UranusInstance.SqlAdminGetOrgRelations,
			orgUuid,
		)
		if err != nil {
			return &ApiTxError{
				Code:    http.StatusInternalServerError,
				Message: "failed to load organization data",
				Err:     err,
			}
		}
		defer rows.Close()

		type OrganizationRecord struct {
			TableName string          `json:"table_name"`
			Record    json.RawMessage `json:"record"`
		}

		for rows.Next() {
			var record OrganizationRecord

			err = rows.Scan(
				&record.TableName,
				&record.Record,
			)
			if err != nil {
				return &ApiTxError{
					Code:    http.StatusInternalServerError,
					Message: "failed to read organization data",
					Err:     err,
				}
			}

			data = append(data, record)
		}

		if err = rows.Err(); err != nil {
			return &ApiTxError{
				Code:    http.StatusInternalServerError,
				Message: "failed to read organization data",
				Err:     err,
			}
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
		gin.H{
			"org_uuid": orgUuid,
			"data":     data,
		},
		"Organization data loaded successfully",
	)
}
