package model

import "encoding/json"

type AdminListPortal struct {
	Uuid            string  `json:"uuid"`
	Name            *string `json:"name"`
	Description     *string `json:"description,omitempty"`
	CanEditPortal   bool    `json:"can_edit_portal"`
	CanDeletePortal bool    `json:"can_delete_portal"`
}

type Portal struct {
	Uuid             string          `json:"uuid"`
	OrgUuid          string          `json:"org_uuid"`
	Slug             *string         `json:"slug"`
	Name             string          `json:"name"`
	Description      *string         `json:"description,omitempty"`
	Filter           json.RawMessage `json:"filter,omitempty"`
	Config           json.RawMessage `json:"config,omitempty"`
	GeometryUuid     *string         `json:"geometry_uuid"`
	GeographicFilter string          `json:"geographic_filter"`
	OrgFilter        string          `json:"org_filter"`
}
