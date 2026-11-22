package v1

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
)

// @Summary Reader Check-In
// @Description Registers a reader's check-in visit to the reading hall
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
// @Router /api/v1/visits/{ticketNumber}/check-in [post]
func (res *Resource) visitsCheckIn(w http.ResponseWriter, r *http.Request) {
	ticketNumber, err := ticketNumberParam(r)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	if err := res.visitMan.CheckInByTicketNumber(r.Context(), ticketNumber); err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
}
