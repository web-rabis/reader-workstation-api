package v1

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/resource/http/reader/v1/dto"
	"github.com/web-rabis/reader-workstation-api/internal/utils"
)

// @Summary Update Reader
// @Description Updates a reader's data by their ticket number
// @Accept json
// @Produce json
// @Tags Reader
// @Param ticketNumber path int true "Reader Ticket Number"
// @Param body body dto.UpdateReaderRequest true "Request"
// @Success 200 {string} string "OK"
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/reader/{ticketNumber} [put]
func (res *Resource) update(w http.ResponseWriter, r *http.Request) {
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

	var request dto.UpdateReaderRequest

	if err = json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}

	if err := request.Validate(); err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}

	reader_, err := res.readerMan.ByTicketNumber(r.Context(), _id)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}

	req, err := request.Reader(reader_)

	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	if req.Barcode == "" {
		req.Barcode, err = generateBarcode(_id)
		if err != nil {
			_ = render.Render(w, r, httperrors.Internal(err))
			return
		}
	}

	var photoBytes []byte
	if request.Photo != "" {
		photoBytes, err = utils.ResizeImage(request.Photo, 1024, 1024, utils.ModeFit, 90)
		if err != nil {
			log.Printf("[ERROR] decode base64 photo error: %s", err)
			photoBytes = nil
		}
	}

	err = res.readerMan.Update(r.Context(), req, photoBytes, userIdFromContext(r))
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	render.JSON(w, r, nil)
}
