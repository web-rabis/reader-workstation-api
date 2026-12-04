package v1

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	readerModel "github.com/web-rabis/reader-client/model"
	readerDto "github.com/web-rabis/reader-workstation-api/internal/resource/http/reader/v1/dto"
	"github.com/web-rabis/reader-workstation-api/internal/utils"
)

// @Summary Create Reader User
// @Description Create Reader User
// @Accept json
// @Produce json
// @Tags Reader
// @Param body body readerDto.CreateReaderRequest true "Request"
// @Success 200 {integer} int64 "Ticket number"
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/reader [post]
func (res *Resource) create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request readerDto.CreateReaderRequest
	var err error

	if err = json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}

	if err := request.Validate(); err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	req, err := request.Reader()
	if err := request.Validate(); err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}

	// Проверка дубликата по ИИН имеет смысл только когда ИИН вообще есть
	// (теперь необязателен для граждан не Казахстана, см. Validate) - при
	// пустом Iin фильтр{Iin: ""} не фильтрует по Iin вовсе
	// (ReaderFilter.Sql: `if f.Iin != "" {...}`), и List без него
	// возвращал бы ВСЕХ читателей библиотеки без ограничения (баг,
	// пойманный 2026-12-08: gRPC "received message larger than max" на
	// ~74MB ответе). Для читателей без ИИН эта проверка просто
	// пропускается - подходящего уникального ключа для нах (DocumentNumber
	// им в ReaderFilter не ищется) сейчас нет.
	if request.Iin != "" {
		filter := &readerModel.ReaderFilter{
			Iin: request.Iin,
		}
		_, readers, err := res.readerMan.List(ctx, filter, nil)
		if err != nil {
			_ = render.Render(w, r, httperrors.Internal(err))
			return
		}
		for _, reader_ := range readers {
			if reader_.Status == "active" {
				_ = render.Render(w, r, httperrors.Internal(errors.New("reader already exists")))
				return
			}
		}
	}
	photoBytes, err := utils.ResizeImage(request.Photo, 1024, 1024, utils.ModeFit, 90)
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}

	ticketNumber, err := res.readerMan.Create(ctx, req, photoBytes, userIdFromContext(r))
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	render.JSON(w, r, ticketNumber)
}
