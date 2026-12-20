package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

type portalGeometry struct {
	Uuid        string                    `json:"uuid"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Order       int                       `json:"order"`
	AdminLevel  *int                      `json:"admin_level"`
	Type        *string                   `json:"type"`
	Geometry    json.RawMessage           `json:"geometry"`
	ChildTypes  []portalGeometryChildType `json:"child_types"`
	Childs      []*portalGeometry         `json:"childs"`
	ParentUuid  *string                   `json:"-"`
}

type portalGeometryChildType struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// GetPortalGeometries returns the hierarchical geometry structure of a portal.
//
// Purpose:
//   - Requires a valid portal UUID as a request parameter.
//   - Retrieves the portal's configured geometries and their geographic data.
//   - Includes geometry descriptions, display order, administrative levels, and
//     types.
//   - Includes child geometry type counts.
//   - Builds a nested hierarchy using parent-child relationships.
//   - Preserves the database ordering of geometries at every hierarchy level.
//   - Returns an empty result when the portal exists but has no geometries.
//   - Returns Not Found if the portal does not exist.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetPortalGeometries(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-portal-geometries")

	portalUuid, ok := apiRequest.RequiredParam(gc, "portalIdentifier")
	if !ok {
		return
	}
	if !app.ValidUuid(portalUuid) {
		apiRequest.Error(http.StatusBadRequest, "parameter portalIdentifier must be a valid UUID")
		return
	}

	rows, err := h.DbPool.Query(
		gc.Request.Context(),
		app.UranusInstance.SqlGetPortalGeometries,
		portalUuid)
	if err != nil {
		debugf("%s, %v", apiRequest.ResponseType, err)
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	portalExists := false
	geometries := make([]*portalGeometry, 0)
	for rows.Next() {
		portalExists = true
		var geometryUuid *string
		geometry := &portalGeometry{}
		err := rows.Scan(
			&geometryUuid,
			&geometry.ParentUuid,
			&geometry.Name,
			&geometry.Description,
			&geometry.Order,
			&geometry.AdminLevel,
			&geometry.Type,
			&geometry.Geometry,
			&geometry.ChildTypes,
		)
		if err != nil {
			debugf("%s, %v", apiRequest.ResponseType, err)
			apiRequest.InternalServerError()
			return
		}
		if geometryUuid != nil {
			geometry.Uuid = *geometryUuid
			geometries = append(geometries, geometry)
		}
	}
	if err := rows.Err(); err != nil {
		debugf("%s, %v", apiRequest.ResponseType, err)
		apiRequest.InternalServerError()
		return
	}
	if !portalExists {
		apiRequest.NotFound("portal not found")
		return
	}

	geometry, err := buildPortalGeometryTree(geometries)
	if err != nil {
		debugf("%s, %v", apiRequest.ResponseType, err)
		apiRequest.InternalServerError()
		return
	}
	apiRequest.Success(http.StatusOK, gin.H{"portal": geometry})
}

// buildPortalGeometryTree builds a nested geometry hierarchy from a flat list
// of geometries.
//
// Purpose:
//   - Indexes geometries by UUID.
//   - Identifies the main geometry as the root node.
//   - Assigns each geometry to its parent.
//   - Preserves the input order when appending child geometries.
//   - Validates that exactly one root geometry exists.
//   - Rejects geometries whose parent is not part of the supplied list.
//   - Detects disconnected cyclic hierarchies.
//   - Returns nil when the input list is empty.
//
// Returns an error if the hierarchy has multiple roots, no root, an invalid
// parent reference, or a cycle.
//
// Status: Active
// Tested: Verified
func buildPortalGeometryTree(geometries []*portalGeometry) (*portalGeometry, error) {
	byUuid := make(map[string]*portalGeometry, len(geometries))
	var root *portalGeometry
	for _, geometry := range geometries {
		geometry.Childs = make([]*portalGeometry, 0)
		byUuid[geometry.Uuid] = geometry
		if geometry.ParentUuid == nil {
			if root != nil {
				return nil, fmt.Errorf("multiple main geometries")
			}
			root = geometry
		}
	}
	if len(geometries) == 0 {
		return nil, nil
	}
	if root == nil {
		return nil, fmt.Errorf("main geometry missing")
	}
	for _, geometry := range geometries {
		if geometry.ParentUuid == nil {
			continue
		}
		parent := byUuid[*geometry.ParentUuid]
		if parent == nil {
			return nil, fmt.Errorf("parent of geometry %s is outside the portal", geometry.Uuid)
		}
		parent.Childs = append(parent.Childs, geometry)
	}

	// With one parent per node, any cycle is disconnected from the root.
	// Check reachability before JSON encoding to reject such invalid hierarchies.
	visited := 0
	pending := []*portalGeometry{root}
	for len(pending) > 0 {
		geometry := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		visited++
		pending = append(pending, geometry.Childs...)
	}
	if visited != len(geometries) {
		return nil, fmt.Errorf("geometry hierarchy contains a cycle")
	}
	return root, nil
}
