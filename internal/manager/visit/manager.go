package visit

import (
	"context"
	"errors"
	"strconv"
	"time"

	ordermodel "github.com/web-rabis/order-client/model"
	readerCli "github.com/web-rabis/reader-client"
	readerClient "github.com/web-rabis/reader-client/client"
	readerModel "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-workstation-api/internal/manager/auth"
	"github.com/web-rabis/reader-workstation-api/internal/manager/ebook"
	"github.com/web-rabis/reader-workstation-api/internal/manager/eorder"
	"github.com/web-rabis/reader-workstation-api/internal/manager/reader"
)

// Статусы визита, возвращаемые Status (см. ниже) - раньше жили прямо в
// HTTP-хендлере (resource/http/visits/v1/status.go); бизнес-правило "что
// считать статусом визита" не должно зависеть от транспорта.
const (
	StatusTicketOrBarcodeRequired = "ticketNumberOrBarcodeRequired"
	StatusTicketOrBarcodeInvalid  = "ticketNumberOrBarcodeInvalid"
	StatusReaderNotFound          = "readerNotFound"
	StatusExpired                 = "expired"
	StatusCheckIin                = "checkIin"
	StatusIn                      = "in"
	StatusOut                     = "out"
	StatusActiveOrders            = "activeOrders"
)

type Order struct {
	Id         int64
	Type       string
	OrderedAt  time.Time
	State      *ordermodel.State
	Department *ordermodel.Department
	Ebook      *Ebook
	Magazine   *Magazine
}
type Ebook struct {
	Id     int64
	Author string
	Title  string
	Inv    *EbookInv
}
type EbookInv struct {
	Id        int64
	InvNumber string
	Barcode   string
}
type Magazine struct {
	Id     int64
	Nkr    int64
	Title  string
	Number string
	Year   string
	Inv    *MagazineInv
}
type MagazineInv struct {
	Id        int64
	InvNumber string
	Barcode   string
}

type StatusResult struct {
	Reader *readerModel.Reader
	Status string
	Since  *time.Time
	Orders []*Order
}

// department (раньше захардкоженные "КР"/"*********" - легаси-костыль)
// убран: branch_id/department_id теперь передаются через tenant-контекст
// grpc-metadata (см. reader-client.WithTenant), а не в теле запроса.
type IManager interface {
	CheckIn(ctx context.Context, ticketNumber int64, user *readerModel.User) error
	CheckOut(ctx context.Context, ticketNumber int64, user *readerModel.User) error
	List(ctx context.Context, filters *readerModel.VisitFilter, paging *readerModel.Paging) (int64, []*readerModel.Visit, error)
	// Status определяет текущий статус визита читателя (по ticketNumber
	// или barcode) и его активные заказы на руках - оркестрирует
	// reader/order/ebook, поэтому живёт здесь, а не в HTTP-хендлере
	// (см. resource/http/visits/v1/status.go).
	Status(ctx context.Context, ticketNumberOrBarcode string) (*StatusResult, error)
	// Today - читатели, у которых сегодня открыт визит (checked_out_at
	// is null). Раньше жило в HTTP-хендлере (visits/today).
	Today(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Visit, error)
	// Statistics - общее число визитов за сегодня и число читателей,
	// сейчас находящихся в зале. Раньше жило в HTTP-хендлере
	// (visits/statistics).
	Statistics(ctx context.Context) (all int64, inHall int64, err error)
	// CheckInByTicketNumber/CheckOutByTicketNumber - раньше жили в HTTP-
	// хендлере (readerCheckInOut): обновляют Reader.LastVisitDate и
	// регистрируют визит; актёр (сотрудник) берётся из контекста запроса
	// (см. userIdFromContext), отдельного похода в БД за его
	// именем/email не требуется - сервер использует только id.
	CheckInByTicketNumber(ctx context.Context, ticketNumber int64) error
	CheckOutByTicketNumber(ctx context.Context, ticketNumber int64) error
	// DashboardStatistics - для главного dashboard'а (решение пользователя,
	// 2026-12-08), отдельно от Statistics (today/inHall).
	// EnrichedVisitStatistics (см. dashboard.go), а не readerModel.
	// VisitStatistics напрямую - ByUser там обогащён именем библиотекаря
	// (reader-сервис отдаёт только user_id) через reader.IManager.
	// LibrarianName (решение пользователя, 2026-12-15).
	DashboardStatistics(ctx context.Context) (*EnrichedVisitStatistics, error)
}

type Manager struct {
	visitCl   readerClient.VisitService
	readerMan reader.IManager
	orderMan  eorder.IManager
	ebookMan  ebook.IManager
}

func NewManager(visitCl readerClient.VisitService, readerMan reader.IManager, orderMan eorder.IManager, ebookMan ebook.IManager) *Manager {
	return &Manager{
		visitCl:   visitCl,
		readerMan: readerMan,
		orderMan:  orderMan,
		ebookMan:  ebookMan,
	}
}

func (m *Manager) CheckIn(ctx context.Context, ticketNumber int64, user *readerModel.User) error {
	return m.visitCl.VisitCheckIn(withTenant(ctx), ticketNumber, user)
}
func (m *Manager) CheckOut(ctx context.Context, ticketNumber int64, user *readerModel.User) error {
	return m.visitCl.VisitCheckOut(withTenant(ctx), ticketNumber, user)
}
func (m *Manager) List(ctx context.Context, filters *readerModel.VisitFilter, paging *readerModel.Paging) (int64, []*readerModel.Visit, error) {
	return m.visitCl.VisitList(withTenant(ctx), filters, paging)
}

// Today - раньше жило в HTTP-хендлере (visits/today): фильтр по
// сегодняшнему дню + открытый визит (checked_out_at is null).
func (m *Manager) Today(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Visit, error) {
	openOnly := true
	start, end := dayRangeHalfOpen(time.Now())
	filter := &readerModel.VisitFilter{
		CheckedInAtLow:  &start,
		CheckedInAtHigh: &end,
		OpenOnly:        &openOnly,
	}
	return m.List(ctx, filter, paging)
}

// Statistics - раньше жило в HTTP-хендлере (visits/statistics).
func (m *Manager) Statistics(ctx context.Context) (int64, int64, error) {
	openOnly := true
	start, end := dayRangeHalfOpen(time.Now())
	filterAll := &readerModel.VisitFilter{
		CheckedInAtLow:  &start,
		CheckedInAtHigh: &end,
	}
	filterInHall := &readerModel.VisitFilter{
		CheckedInAtLow:  &start,
		CheckedInAtHigh: &end,
		OpenOnly:        &openOnly,
	}
	paging := &readerModel.Paging{Offset: 0, Limit: 1}
	all, _, err := m.List(ctx, filterAll, paging)
	if err != nil {
		return 0, 0, err
	}
	inHall, _, err := m.List(ctx, filterInHall, paging)
	if err != nil {
		return 0, 0, err
	}
	return all, inHall, nil
}

func (m *Manager) CheckInByTicketNumber(ctx context.Context, ticketNumber int64) error {
	reader_, err := m.touchLastVisit(ctx, ticketNumber)
	if err != nil {
		return err
	}
	return m.CheckIn(ctx, reader_.TicketNumber, &readerModel.User{Id: userIdFromContext(ctx)})
}

func (m *Manager) CheckOutByTicketNumber(ctx context.Context, ticketNumber int64) error {
	reader_, err := m.touchLastVisit(ctx, ticketNumber)
	if err != nil {
		return err
	}
	return m.CheckOut(ctx, reader_.TicketNumber, &readerModel.User{Id: userIdFromContext(ctx)})
}

// touchLastVisit - обновляет Reader.LastVisitDate перед check-in/out;
// раньше жило в HTTP-хендлере (readerCheckInOut). Department на Reader
// больше нет (branch_id/department_id идут через tenant-контекст
// grpc-metadata, см. withTenant), поэтому тут нечего проставлять, кроме
// времени визита.
func (m *Manager) touchLastVisit(ctx context.Context, ticketNumber int64) (*readerModel.Reader, error) {
	reader_, err := m.readerMan.ByTicketNumber(ctx, ticketNumber)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	reader_.LastVisitDate = &now
	if err := m.readerMan.Update(ctx, reader_, nil, userIdFromContext(ctx)); err != nil {
		return nil, err
	}
	return reader_, nil
}

func (m *Manager) Status(ctx context.Context, ticketNumberOrBarcode string) (*StatusResult, error) {
	reader_, status, err := m.resolveReader(ctx, ticketNumberOrBarcode)
	if err != nil {
		return nil, err
	}
	if status != StatusIn && status != StatusOut {
		var since *time.Time
		if reader_ != nil {
			since = reader_.LastVisitDate
		}
		return &StatusResult{Reader: reader_, Status: status, Since: since, Orders: []*Order{}}, nil
	}
	orders, err := m.orders(ctx, reader_)
	if err != nil {
		return nil, err
	}
	if len(orders) > 0 {
		status = StatusActiveOrders
	}
	return &StatusResult{Reader: reader_, Status: status, Since: reader_.LastVisitDate, Orders: orders}, nil
}

func (m *Manager) resolveReader(ctx context.Context, ticketNumberOrBarcode string) (*readerModel.Reader, string, error) {
	if ticketNumberOrBarcode == "" {
		return nil, StatusTicketOrBarcodeRequired, nil
	}
	reader_, err := m.readerMan.ByBarcode(ctx, ticketNumberOrBarcode)
	if err != nil {
		ticketNumber, convErr := strconv.ParseInt(ticketNumberOrBarcode, 10, 64)
		if convErr != nil {
			return nil, StatusTicketOrBarcodeInvalid, nil
		}
		reader_, err = m.readerMan.ByTicketNumber(ctx, ticketNumber)
		if err != nil {
			return nil, StatusReaderNotFound, nil
		}
	}
	if reader_.ExpirationDate != nil && reader_.ExpirationDate.Before(time.Now()) {
		return reader_, StatusExpired, nil
	}
	// Проверка "несколько активных читателей с одним ИИН" имеет смысл,
	// только когда ИИН вообще есть: у читателя не из Казахстана он
	// необязателен (см. KazakhstanCitizenshipId в dto/create.go,update.go)
	// и обычно пуст. ReaderFilter.Sql не накладывает условие по Iin вовсе,
	// если оно пустое (аналог бага, пойманного 2026-12-08 с лимитом List),
	// так что List() при пустом Iin вернул бы ВСЕХ активных читателей
	// библиотеки - activeCnt>1 был бы почти всегда true, и статус
	// checkIin ложно выставлялся бы на каждый контроль иностранного
	// читателя (баг, пойманный 2026-12-07).
	if reader_.Iin != "" {
		filter := &readerModel.ReaderFilter{Iin: reader_.Iin}
		_, readers, err := m.readerMan.List(ctx, filter, nil)
		if err != nil {
			return nil, "", errors.New("reader by iin not found")
		}
		var activeCnt int
		for _, rd := range readers {
			if rd.Status == "active" {
				activeCnt++
			}
		}
		if activeCnt > 1 {
			return reader_, StatusCheckIin, nil
		}
	}
	// "в зале"/"вышел" определяется открытым визитом (visit.checked_out_at
	// is null), а не текстовым полем на Reader (раньше - захардкоженный
	// "*********" в Department, легаси-костыль).
	openOnly := true
	_, visits, err := m.List(ctx, &readerModel.VisitFilter{
		TicketNumber: &reader_.TicketNumber,
		OpenOnly:     &openOnly,
	}, nil)
	if err != nil {
		return reader_, "", err
	}
	if len(visits) == 0 {
		return reader_, StatusOut, nil
	}
	return reader_, StatusIn, nil
}

func (m *Manager) orders(ctx context.Context, reader_ *readerModel.Reader) ([]*Order, error) {
	orderFilter := ordermodel.OrderFilters{
		TicketNumber: reader_.TicketNumber,
		States:       []string{ordermodel.OrderStateInHands},
	}
	paging := &ordermodel.Paging{SortKey: "ordered_date", SortVal: -1}
	orders, err := m.orderMan.List(ctx, &orderFilter, paging)
	if err != nil {
		return nil, errors.New("orders by ticket number not found")
	}
	result := make([]*Order, len(orders))
	for i, order := range orders {
		o := &Order{
			Id:         order.Id,
			OrderedAt:  order.CreatedAt,
			Department: order.Department,
			State:      order.State,
		}
		if order.EbookId != 0 {
			o.Type = "ebook"
			b, err := m.ebookMan.EbookById(ctx, order.EbookId)
			if err != nil {
				return nil, err
			}
			o.Ebook = &Ebook{
				Id:     b.Id,
				Author: b.Author,
				Title:  b.Title,
			}
			if order.EbookInvId != 0 {
				ebookInv, err := m.ebookMan.InvById(ctx, order.EbookId, order.EbookInvId)
				if err != nil {
					return nil, err
				}
				o.Ebook.Inv = &EbookInv{
					Id:        order.EbookInvId,
					InvNumber: order.InvNumber,
					Barcode:   order.Barcode,
				}
				if ebookInv != nil {
					o.Ebook.Inv.InvNumber = ebookInv.InvNumber
					o.Ebook.Inv.Barcode = ebookInv.Barcode
				}
			} else {
				o.Ebook.Inv = &EbookInv{
					InvNumber: order.InvNumber,
					Barcode:   order.Barcode,
				}
			}
		} else {
			o.Type = "magazine"
			o.Magazine = &Magazine{
				Inv: &MagazineInv{
					Id:        0,
					InvNumber: order.InvNumber,
					Barcode:   order.Barcode,
				},
			}
			if order.Periodical != nil {
				o.Magazine.Id = order.Periodical.Id
				o.Magazine.Nkr = order.Periodical.Nkr
				o.Magazine.Title = order.Periodical.Title
				o.Magazine.Number = order.Periodical.Number
				o.Magazine.Year = order.Periodical.YearEdition
			}
		}
		result[i] = o
	}
	return result, nil
}

func withTenant(ctx context.Context) context.Context {
	return readerCli.WithTenant(ctx,
		int64(ctx.Value(auth.LibraryIDKey).(float64)),
		int64(ctx.Value(auth.BranchIDKey).(float64)),
		int64(ctx.Value(auth.DepartmentIDKey).(float64)),
	)
}

// userIdFromContext - id сотрудника из JWT-контекста запроса (auth-
// middleware кладёт его в ctx ещё на HTTP-уровне, см.
// manager/auth.NewUserAccessCtx); 0, если запрос выполнен без
// аутентификации сотрудника.
func userIdFromContext(ctx context.Context) int64 {
	v := ctx.Value(auth.UserIDKey)
	if v == nil {
		return 0
	}
	return int64(v.(float64))
}

func startOfDay(t time.Time) time.Time {
	y, mo, d := t.Date()
	return time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
}

func dayRangeHalfOpen(t time.Time) (start, end time.Time) {
	start = startOfDay(t)
	end = start.Add(24 * time.Hour) // [start, end)
	return
}
