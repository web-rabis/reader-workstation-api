package v1

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/resource/http/visits/v1/dto"
)

// @Summary Visits Today
// @Description Returns a paginated list of readers currently checked into the hall today
// @Accept json
// @Produce json
// @Tags Visits
// @Success 200 {object} dto.VisitsTodayResponse
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/visits/today [get]
func (res *Resource) visitsToday(w http.ResponseWriter, r *http.Request) {
	paging, err := PagingParse(r)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	count, list, err := res.visitMan.Today(r.Context(), paging)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	render.JSON(w, r, dto.VisitsTodayResponse{
		Result: list,
		Count:  count,
	})
}
