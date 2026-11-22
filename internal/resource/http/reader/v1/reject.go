package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
)

// @Summary Reject Reader
// @Description Rejects a reader registration request
// @Accept json
// @Produce json
// @Tags Reader
// @Param ticketNumber path int true "Reader Ticket Number"
// @Success 200 {string} string "OK"
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/reader/{ticketNumber}/reject [put]
func (res *Resource) reject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "ticketNumber")
	if id == "" {
		_ = render.Render(w, r, httperrors.BadRequest(errors.New("id is required")))
		return
	}
	_id, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	err = res.readerMan.Reject(r.Context(), _id, userIdFromContext(r))
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	render.JSON(w, r, nil)
}
