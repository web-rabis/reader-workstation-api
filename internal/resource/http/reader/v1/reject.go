package v1

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/resource/http/reader/v1/dto"
)

// @Summary Reject Reader
// @Description Rejects a reader registration request
// @Accept json
// @Produce json
// @Tags Reader
// @Param ticketNumber path int true "Reader Ticket Number"
// @Success 200 {object} dto.RejectReaderResponse
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 409 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/reader/{ticketNumber}/reject [put]
func (res *Resource) reject(w http.ResponseWriter, r *http.Request) {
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
	result, err := res.readerMan.Reject(r.Context(), _id, userIdFromContext(r))
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	if result.AlreadyProcessed && result.Status != "rejected" {
		// Защита от двойного решения по заявке (решение пользователя,
		// 2026-12-15: "может и быть с тем кто хотел отклонить а он уже
		// одобрен") - кто-то другой успел обработать её иначе (например,
		// уже одобрил), пока этот запрос выполнялся - итог несовместим с
		// тем, что пытался сделать этот запрос, сообщаем конфликтом.
		// Если же итоговый статус - "rejected" (кто-то другой её уже
		// отклонил), см. ветку ниже - это идемпотентный успех, не ошибка.
		_ = render.Render(w, r, httperrors.Conflict(fmt.Errorf("reader %d already processed, current status: %s", _id, result.Status)))
		return
	}
	render.JSON(w, r, dto.RejectReaderResponse{Status: result.Status})
}
