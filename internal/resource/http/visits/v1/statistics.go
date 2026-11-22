package v1

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/resource/http/visits/v1/dto"
)

// @Summary Visits Statistics
// @Description Returns today's total visits count and the count of readers currently in the hall
// @Accept json
// @Produce json
// @Tags Visits
// @Success 200 {object} dto.VisitsStatisticsResponse
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/visits/statistics [get]
func (res *Resource) visitsStatistics(w http.ResponseWriter, r *http.Request) {
	all, inHall, err := res.visitMan.Statistics(r.Context())
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	render.JSON(w, r, dto.VisitsStatisticsResponse{
		All:    all,
		InHall: inHall,
	})
}
