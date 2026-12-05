package v1

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/manager/reader"
	"github.com/web-rabis/reader-workstation-api/internal/manager/visit"
)

type statisticsResponse struct {
	Readers *reader.EnrichedReaderStatistics `json:"readers"`
	Visits  *visit.EnrichedVisitStatistics   `json:"visits"`
}

// @Summary Dashboard Statistics
// @Description Reader/visit statistics for the main dashboard - today (calendar day so far) plus completed yesterday/week/month calendar periods, broken down by gender/age, reader source (online vs librarian), librarian audit actions (renewal/edit/reject/delete), and who checked readers in/out - all with names resolved via sso.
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
