package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// Purpose: Retrieves all venues and their associated spaces that can be chosen
// for events of the specified organization.
// Groups spaces under their respective venues and returns the result as a
// structured response.

// Status: Active
// Tested: Not verified
// Permission checks:
//   - Retrieves venues based on the OrgPermChooseVenue permission.
//   - Permission filtering is handled by SqlAdminGetOrgChoosableVenues.

// TODO:
//   - Check rows.Err() after iterating over the query results.
//   - Consider sorting venues and spaces for a deterministic response order.

// AdminGetOrgChoosableVenues returns all venues that can be chosen for events of an organization.
func (h *ApiHandler) AdminGetOrgChoosableVenues(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "admin-get-org-choosable-venues")
	ctx := gc.Request.Context()

	type VenueSpaceRow struct {
		OrgUuid     *string         `db:"org_uuid"`
		OrgName     *string         `db:"org_name"`
		VenueUuid   *string         `db:"venue_uuid"`
		VenueName   *string         `db:"venue_name"`
		SpaceUuid   *string         `db:"space_uuid"`
		SpaceName   *string         `db:"space_name"`
		City        *string         `db:"city"`
		Country     *string         `db:"country"`
		Point       *string         `db:"point"`
		Scope       string          `db:"scope"`
		Permissions app.Permissions `db:"permissions"`
	}

	type Response struct {
		Venues []model.VenueInfo `json:"venues"`
	}

	orgUuid, ok := apiRequest.RequiredParam(gc, "orgUuid")
	if !ok {
		return
	}

	var venues []model.VenueInfo

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {
		rows, err := tx.Query(
			ctx,
			app.UranusInstance.SqlAdminGetOrgChoosableVenues,
			orgUuid,
			app.OrgPermChooseVenue)

		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			return TxInternalError(nil)
		}

		defer rows.Close()

		venuesMap := make(map[string]*model.VenueInfo)

		for rows.Next() {
			var vs VenueSpaceRow

			err := rows.Scan(
				&vs.OrgUuid,
				&vs.OrgName,
				&vs.VenueUuid,
				&vs.VenueName,
				&vs.SpaceUuid,
				&vs.SpaceName,
				&vs.City,
				&vs.Country,
				&vs.Point,
				&vs.Scope,
				&vs.Permissions,
			)

			if err != nil {
				debugf("%s, %s", apiRequest.ResponseType, err.Error())
				return TxInternalError(nil)
			}

			if vs.OrgUuid != nil && vs.VenueUuid != nil && vs.VenueName != nil {
				venue, ok := venuesMap[*vs.VenueUuid]

				if !ok {
					venue = &model.VenueInfo{
						Uuid:    *vs.VenueUuid,
						Name:    *vs.VenueName,
						OrgUuid: *vs.OrgUuid,
						City:    vs.City,
						Country: vs.Country,
						Scope:   vs.Scope,
						Point:   vs.Point,
						Spaces:  []model.ChoosableSpaceInfo{},
					}
					venuesMap[*vs.VenueUuid] = venue
				}

				// Add space (if exists)
				if vs.SpaceUuid != nil && vs.SpaceName != nil {
					venue.Spaces = append(venue.Spaces, model.ChoosableSpaceInfo{
						Uuid: *vs.SpaceUuid,
						Name: *vs.SpaceName,
					})
				}
			}
		}

		venues = make([]model.VenueInfo, 0, len(venuesMap))
		for _, v := range venuesMap {
			venues = append(venues, *v)
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	apiRequest.SetMeta("venue_count", len(venues))
	apiRequest.Success(http.StatusOK, Response{Venues: venues})
}
