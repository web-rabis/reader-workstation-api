package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth"

	readerModel "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-workstation-api/internal/manager/auth"
	"github.com/web-rabis/reader-workstation-api/internal/manager/visit"
)

// Resource - вынесено из reader/v1 в отдельный ресурс /api/v1/visits:
// домен визитов (check-in/check-out/today/statistics/status) концептуально
// не часть CRUD читателя. Вся бизнес-логика (резолв читателя, подсчёт
// активных визитов/заказов, обновление LastVisitDate) живёт в
// visit.IManager - здесь остаётся только HTTP-маппинг.
type Resource struct {
	path     string
	authMan  *auth.Manager
	visitMan visit.IManager
}

func NewVisitsResource(basePath string,
	authMan *auth.Manager,
	visitMan visit.IManager) *Resource {
	return &Resource{
		path:     basePath,
		authMan:  authMan,
		visitMan: visitMan,
	}
}

func (res *Resource) Path() string {
	return res.path
}

func (res *Resource) Routes() chi.Router {
	r := chi.NewRouter()

	r.Group(func(r chi.Router) {
		r.Use(jwtauth.Verifier(res.authMan.JWTAuth()))
		r.Use(auth.NewUserAccessCtx(res.authMan.JWTKey()).ChiMiddleware)
		r.Get("/today", res.visitsToday)
		r.Get("/statistics", res.visitsStatistics)
		r.Get("/{ticketNumber}/status", res.visitsStatus)
		r.Post("/{ticketNumber}/check-in", res.visitsCheckIn)
		r.Post("/{ticketNumber}/check-out", res.visitsCheckOut)
	})

	return r
}

func PagingParse(r *http.Request) (*readerModel.Paging, error) {
	paging := &readerModel.Paging{SortKey: "ticket_num", SortVal: -1}

	if limitParam := r.URL.Query().Get("limit"); limitParam != "" {
		limit, err := strconv.Atoi(limitParam)
		if err != nil {
			return nil, err
		}
		paging.Limit = int64(limit)
	}

	if pageParam := r.URL.Query().Get("skip"); pageParam != "" {
		page, err := strconv.Atoi(pageParam)
		if err != nil {
			return nil, err
		}
		skip := page - 1
		if paging.Limit != 0 {
			skip = int(paging.Limit) * skip
		} else {
			skip = skip * 10
		}
		paging.Offset = int64(skip)
	}

	if orderParam := r.URL.Query().Get("order"); orderParam != "" {
		sortVal, err := strconv.Atoi(orderParam)
		if err != nil {
			return nil, err
		}

		if sortVal == 0 {
			sortVal = -1
		}

		//nolint:gosec
		paging.SortVal = int32(sortVal)
	}

	if sortKeyFromQuery := r.URL.Query().Get("orderBy"); sortKeyFromQuery != "" {
		if sortKeyFromQuery == "ticketNumber" {
			sortKeyFromQuery = "ticket_num"
		}
		paging.SortKey = sortKeyFromQuery
	}

	return paging, nil
}

func ticketNumberParam(r *http.Request) (int64, error) {
	id := chi.URLParam(r, "ticketNumber")
	if id == "" {
		return 0, errors.New("ticketNumber is required")
	}
	return strconv.ParseInt(id, 10, 64)
}
