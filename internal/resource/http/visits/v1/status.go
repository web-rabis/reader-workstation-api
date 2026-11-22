package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	"github.com/web-rabis/reader-workstation-api/internal/manager/visit"
	"github.com/web-rabis/reader-workstation-api/internal/resource/http/visits/v1/dto"
)

// @Summary Reader Visit Status
// @Description Returns a reader's current visit status by ticket number or barcode, including any active orders
// @Accept json
// @Produce json
// @Tags Visits
// @Param ticketNumber path string true "Reader Ticket Number or Barcode"
// @Success 200 {object} dto.VisitsStatusResponse
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/visits/{ticketNumber}/status [get]
func (res *Resource) visitsStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "ticketNumber")
	result, err := res.visitMan.Status(r.Context(), id)
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	render.JSON(w, r, dto.VisitsStatusResponse{
		Reader: result.Reader,
		Status: result.Status,
		Since:  result.Since,
		Orders: mapOrders(result.Orders),
	})
}

func mapOrders(orders []*visit.Order) []dto.Order {
	list := make([]dto.Order, len(orders))
	for i, o := range orders {
		list[i] = dto.Order{
			Id:         o.Id,
			Type:       o.Type,
			OrderedAt:  o.OrderedAt,
			Status:     o.State,
			Department: o.Department,
			Ebook:      mapEbook(o.Ebook),
			Magazine:   mapMagazine(o.Magazine),
		}
	}
	return list
}
func mapEbook(e *visit.Ebook) *dto.Ebook {
	if e == nil {
		return nil
	}
	return &dto.Ebook{
		Id:     e.Id,
		Author: e.Author,
		Title:  e.Title,
		Inv:    mapEbookInv(e.Inv),
	}
}
func mapEbookInv(inv *visit.EbookInv) *dto.EbookInv {
	if inv == nil {
		return nil
	}
	return &dto.EbookInv{Id: inv.Id, InvNumber: inv.InvNumber, Barcode: inv.Barcode}
}
func mapMagazine(mz *visit.Magazine) *dto.Magazine {
	if mz == nil {
		return nil
	}
	return &dto.Magazine{
		Id:     mz.Id,
		Nkr:    mz.Nkr,
		Title:  mz.Title,
		Number: mz.Number,
		Year:   mz.Year,
		Inv:    mapMagazineInv(mz.Inv),
	}
}
func mapMagazineInv(inv *visit.MagazineInv) *dto.MagazineInv {
	if inv == nil {
		return nil
	}
	return &dto.MagazineInv{Id: inv.Id, InvNumber: inv.InvNumber, Barcode: inv.Barcode}
}
