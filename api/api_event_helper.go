package api

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sndcds/uranus/app"
)

// TODO: Docs

// GetUserEventOrgPermissionsTx fetches a user's permission for the organizer of an event within a transaction.
func (h *ApiHandler) GetUserEventOrgPermissionsTx(
	ctx context.Context,
	tx pgx.Tx,
	userUuid string,
	eventUuid string,
) (app.Permissions, error) {
	var permissions pgtype.Int8

	err := tx.QueryRow(
		ctx,
		app.UranusInstance.SqlGetUserEventPermissions,
		userUuid,
		eventUuid,
	).Scan(&permissions)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}

	if !permissions.Valid {
		return 0, nil
	}

	return app.Permissions(permissions.Int64), nil
}

// GetUserEventOrganizerPermissions fetches a user's permission for the organizer of an event.
func (h *ApiHandler) GetUserEventOrganizerPermissions(
	ctx context.Context,
	userUuid string,
	eventUuid string,
) (app.Permissions, error) {

	var permissions pgtype.Int8

	err := h.DbPool.QueryRow(
		ctx,
		app.UranusInstance.SqlGetUserEventPermissions,
		userUuid,
		eventUuid,
	).Scan(&permissions)

	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, app.ErrNoRows
		}
		return 0, err
	}

	if !permissions.Valid {
		return 0, nil
	}

	return app.Permissions(permissions.Int64), nil
}
