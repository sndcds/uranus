package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// GetChoosableEventGenres returns the available event genres for a given event type.
//
// Purpose:
//   - Returns the list of selectable event genres.
//   - Filters genres by event type and language.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetChoosableEventGenres(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-choosable-event-genres")
	ctx := gc.Request.Context()

	eventTypeIdStr := gc.Param("eventTypeId")
	eventTypeId, err := strconv.Atoi(eventTypeIdStr)
	if err != nil {
		apiRequest.Error(http.StatusBadRequest, "parameter eventTypeId is invalid")
		return
	}
	apiRequest.SetMeta("event_type_id", eventTypeId)

	lang := gc.DefaultQuery("lang", "en")
	apiRequest.SetMeta("lang", lang)

	query := app.UranusInstance.SqlGetChoosableEventGenres

	rows, err := h.DbPool.Query(ctx, query, eventTypeId, lang)
	if err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}
	defer rows.Close()

	type Genre struct {
		TypeId int    `json:"id"`
		Name   string `json:"name"`
	}

	genres := make([]Genre, 0)

	for rows.Next() {
		var genre Genre
		err := rows.Scan(&genre.TypeId, &genre.Name)
		if err != nil {
			debugf("%s, %s", apiRequest.ResponseType, err.Error())
			apiRequest.InternalServerError()
			return
		}

		genres = append(genres, genre)
	}

	if err := rows.Err(); err != nil {
		debugf("%s, %s", apiRequest.ResponseType, err.Error())
		apiRequest.InternalServerError()
		return
	}

	apiRequest.Success(http.StatusOK, genres)
}
