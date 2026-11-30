package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/utils"
)

// sizeParam парсит необязательные query-параметры width/height. Если не
// переданы (или некорректны) - возвращает 0, что для utils.ResizePhoto
// означает "не изменять соответствующий размер".
func sizeParam(r *http.Request, name string) int {
	v, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return 0
	}
	return v
}

// @Summary Type Card Photo By Key
// @Description Returns a type card's photo by its storage key - pass TypeCard.PhotoKey for the main photo or TypeCard.TitlePhotoKey for the title photo. If width/height are omitted, the photo is returned as is, otherwise it's fit into the given box preserving aspect ratio.
// @Accept json
// @Produce json
// @Tags Dictionary
// @Param photoKey path string true "Photo Key (TypeCard.PhotoKey or TypeCard.TitlePhotoKey)"
// @Param width query int false "Target width in pixels"
// @Param height query int false "Target height in pixels"
// @Success 200 {string} string "base64-encoded photo"
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/dictionary/type-card/photo/{photoKey} [get]
func (res *Resource) typeCardPhotoByKey(w http.ResponseWriter, r *http.Request) {
	photoKey := chi.URLParam(r, "photoKey")
	if photoKey == "" {
		_ = render.Render(w, r, httperrors.BadRequest(errors.New("photoKey is required")))
		return
	}
	photo, err := res.dictionaryMan.TypeCardPhotoByKey(r.Context(), photoKey)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	resized, err := utils.ResizePhoto(photo, sizeParam(r, "width"), sizeParam(r, "height"))
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	render.JSON(w, r, resized)
}
