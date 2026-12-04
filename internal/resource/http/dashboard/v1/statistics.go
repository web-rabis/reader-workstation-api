package v1

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	readerModel "github.com/web-rabis/reader-client/model"
)

type statisticsResponse struct {
	Readers *readerModel.ReaderStatistics `json:"readers"`
	Visits  *readerModel.VisitStatistics  `json:"visits"`
}

// @Summary Dashboard Statistics
// @Description Reader/visit statistics for the main dashboard - counts over rolling yesterday(24h)/week(7d)/month(30d) windows, broken down by gender and age, plus reader source (online registration vs added by a librarian).
// @Accept json
// @Produce json
// @Tags Dashboard
// @Success 200 {object} statisticsResponse
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/dashboard/statistics [get]
func (res *Resource) statistics(w http.ResponseWriter, r *http.Request) {
	readerStats, err := res.readerMan.DashboardStatistics(r.Context())
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	visitStats, err := res.visitMan.DashboardStatistics(r.Context())
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	render.JSON(w, r, statisticsResponse{Readers: readerStats, Visits: visitStats})
}
