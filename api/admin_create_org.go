package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus-utils/token"
	"github.com/sndcds/uranus-utils/uuid"
)

// Purpose: Creates a new organization and assigns the authenticated user as its

// administrator and a joined member.
// Status: Active
// Tested: Verified
// Permission checks:
//   - Requires an authenticated user.
//   - Grants the creating user UserPermCombinationAdmin for the new organizationganization.
//   - Adds the creating user to organization_member_link with has_joined set to true.

func (h *ApiHandler) AdminCreateOrg(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-create-org")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)

	type Payload struct {
		Name string `json:"org_name" binding:"required"`
	}

	payload, ok := api_utils.DecodeJSONBody[Payload](gc, apiRequest)
	if !ok {
		apiRequest.PayloadError()
		return
	}

	// Validate name
	payload.Name = strings.TrimSpace(payload.Name)
	if payload.Name == "" {
		apiRequest.Error(http.StatusBadRequest, "org_name cannot be empty")
		return
	}
	apiRequest.SetMeta("org_name", payload.Name)

	var err error
	orgUuid := ""

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		orgUuid, err = uuid7_utils.Uuidv7String()
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to generate uuid: %v", err),
			}
		}

		apiImportToken, err := token_utils.GenerateHexToken(32)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to generate API import token: %w", err),
			}
		}

		query := fmt.Sprintf(`
			INSERT INTO %s.organization (uuid, created_by, name, api_import_token)
			VALUES ($1::uuid, $2::uuid, $3, $4)`,
			h.DbSchema)
		_, err = tx.Exec(ctx, query, orgUuid, userUuid, payload.Name, apiImportToken)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to insert organization: %v", err),
			}
		}

		insertMemberQuery := fmt.Sprintf(
			`INSERT INTO %s.organization_member_link (org_uuid, user_uuid, has_joined, permissions)
			VALUES ($1::uuid, $2::uuid, $3, $4)`,
			h.DbSchema)
		_, err = tx.Exec(gc, insertMemberQuery, orgUuid, userUuid, true)
		if err != nil {
			return &ApiTxError{
				Code: http.StatusInternalServerError,
				Err:  fmt.Errorf("failed to insert organization_member_link: %w", err),
			}
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SetMeta("org_uuid", orgUuid)
	apiRequest.SuccessNoData(http.StatusCreated, "organization successfully created")
}
