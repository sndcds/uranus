package app

import "errors"

var (
	ErrForbidden        = errors.New("forbidden")
	ErrPermissionDenied = errors.New("permission denied")

	// Data
	ErrNoRows = errors.New("no rows")

	// Event
	ErrEventNotFound     = errors.New("event not found")
	ErrEventDateNotFound = errors.New("event date not found")
)
