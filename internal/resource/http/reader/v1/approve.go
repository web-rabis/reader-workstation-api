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

// @Summary Approve Reader
// @Description Approves a reader registration request and issues a ticket number and barcode
// @Accept json
// @Produce json
// @Tags Reader
// @Param ticketNumber path int true "Reader Ticket Number"
// @Success 200 {object} dto.ApproveReaderResponse
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/reader/{ticketNumber}/approve [put]
func (res *Resource) approve(w http.ResponseWriter, r *http.Request) {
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
	result, err := res.readerMan.Approve(r.Context(), _id, userIdFromContext(r))
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	if result.AlreadyProcessed && result.Status != "active" {
		// Защита от двойного одобрения (решение пользователя, 2026-12-15):
		// кто-то другой уже обработал эту заявку между тем, как библиотекарь
		// открыл её и нажал "Одобрить" - result при этом содержит её
		// АКТУАЛЬНОЕ состояние (см. reader.Manager.Approve), не то, что
		// пытался применить этот запрос. Если итоговый статус - НЕ "active"
		// (т.е. кто-то другой отклонил/удалил, а не одобрил), это настоящий
		// конфликт: желаемый этим запросом результат недостижим, сообщаем
		// ошибкой. Если же статус - "active" (см. ветку ниже, в HTTP 200),
		// это не конфликт - см. комментарий у Approve (решение
		// пользователя, 2026-12-15: "а может сделать идемпотентным").
		_ = render.Render(w, r, httperrors.Conflict(fmt.Errorf("reader %d already processed, current status: %s", result.TicketNumber, result.Status)))
		return
	}
	// Approve идемпотентен (решение пользователя, 2026-12-15): если читатель
	// уже "active" - неважно, эта попытка его только что одобрила, или кто-то
	// другой успел раньше (AlreadyProcessed=true) - желаемый результат уже
	// достигнут, это не ошибка, а успех с текущим (актуальным) состоянием.
	response := dto.ApproveReaderResponse{
		OldTicketNumber: result.OldTicketNumber,
		Barcode:         result.Barcode,
		TicketNumber:    result.TicketNumber,
		Status:          result.Status,
	}
	if result.ExpirationDate != nil {
		response.ExpirationDate = *result.ExpirationDate
	}
	render.JSON(w, r, response)
}
