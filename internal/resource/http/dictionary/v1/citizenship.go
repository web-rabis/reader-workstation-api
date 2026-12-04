package v1

import (
	"net/http"

	"github.com/go-chi/render"
	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/model"

	readerModel "github.com/web-rabis/reader-client/model"
)

// @Summary Dictionary Citizenship
// @Description Dictionary Citizenship (country) - separate from Nationality (ethnicity). Id=1 is Kazakhstan.
// @Accept json
// @Produce json
// @Tags Dictionary
// @Success 200 {array} readerModel.Dictionary
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/dictionary/citizenship [get]
func (res *Resource) getCitizenship(w http.ResponseWriter, r *http.Request) {
	paging, err := readerModel.PagingParseFromHttp(r)
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	if paging.SortKey == "" {
		paging.SortKey = "name"
		paging.SortVal = 1
	}
	count, l, err := res.dictionaryMan.CitizenshipList(r.Context(), paging)
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	render.JSON(w, r, model.ListResponse{Count: count, Result: l})
}
