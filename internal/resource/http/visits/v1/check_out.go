package v1

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
)

// @Summary Reader Check-Out
// @Description Registers a reader's check-out visit from the reading hall
// @Accept json
// @Produce json
// @Tags Visits
// @Param ticketNumber path int true "Reader Ticket Number"
// @Success 200 {string} string "OK"
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/visits/{ticketNumber}/check-out [post]
func (res *Resource) visitsCheckOut(w http.ResponseWriter, r *http.Request) {
	ticketNumber, err := ticketNumberParam(r)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	if err := res.visitMan.CheckOutByTicketNumber(r.Context(), ticketNumber); err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
}
