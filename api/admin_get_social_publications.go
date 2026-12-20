package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// TODO: Docs

func (h *ApiHandler) AdminGetSocialPublications(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-social-publications")
	ctx := gc.Request.Context()
	userUuid := h.userUuid(gc)
	if !app.ValidUuid(userUuid) {
		apiRequest.Error(http.StatusUnauthorized, "authentication required")
		return
	}

	query := h.socialPublicationQuery() + fmt.Sprintf(`
		JOIN %s.social_post s ON s.uuid = p.social_post_uuid
		WHERE EXISTS (
			SELECT 1
			FROM %s.organization_member_link m
			WHERE m.org_uuid = s.org_uuid
			  	AND m.user_uuid = $1
			  	AND m.has_joined = TRUE
			  	AND (m.permissions & $2) = $2
		)`,
		h.DbSchema,
		h.DbSchema,
	)

	args := []any{userUuid, int64(app.UserPermEditOrg)}
	for _, field := range []struct{ name, column string }{
		{"org_uuid", "s.org_uuid"},
		{"social_post_uuid", "p.social_post_uuid"},
		{"social_post_target_uuid", "p.social_post_target_uuid"},
	} {
		if value, exists := gc.GetQuery(field.name); exists {
			if !app.ValidUuid(value) {
				apiRequest.Error(http.StatusBadRequest, field.name+" must be a valid UUID")
				return
			}
			args = append(args, value)
			query += fmt.Sprintf(" AND %s = $%d", field.column, len(args))
		}
	}
	if status, exists := gc.GetQuery("status"); exists {
		if status != "publishing" && status != "published" && status != "failed" && status != "uncertain" {
			apiRequest.Error(http.StatusBadRequest, "invalid publication status")
			return
		}
		args = append(args, status)
		query += fmt.Sprintf(" AND p.status = $%d", len(args))
	}
	query += " ORDER BY p.created_at, p.uuid"
	rows, err := h.DbPool.Query(ctx, query, args...)
	if err != nil {
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	publications := make([]model.SocialPublication, 0)
	for rows.Next() {
		publication, err := scanSocialPublication(rows)
		if err != nil {
			apiRequest.InternalServerError()
			return
		}
		publications = append(publications, publication)
	}
	if rows.Err() != nil {
		apiRequest.InternalServerError()
		return
	}
	apiRequest.Success(http.StatusOK, gin.H{"publications": publications})
}
