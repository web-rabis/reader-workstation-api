package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/resource/http/reader/v1/dto"
)

// @Summary Reader By Global Ticket Number
// @Description Returns a reader by their global ticket number (internal surrogate id, e.g. from a visit record)
// @Accept json
// @Produce json
// @Tags Reader
// @Param globalTicketNumber path int true "Reader Global Ticket Number"
// @Success 200 {object} dto.ByIdResponse
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/reader/global/{globalTicketNumber} [get]
func (res *Resource) byGlobalTicketNumber(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "globalTicketNumber")
	if id == "" {
		_ = render.Render(w, r, httperrors.BadRequest(errors.New("globalTicketNumber is required")))
		return
	}
	_id, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	reader, err := res.readerMan.ByGlobalTicketNumber(r.Context(), _id)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	render.JSON(w, r, dto.ByIdResponse{
		Result: reader,
	})
}
