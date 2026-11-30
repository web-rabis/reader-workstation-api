package v1

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth"

	readerModel "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-workstation-api/internal/manager/auth"
	"github.com/web-rabis/reader-workstation-api/internal/manager/reader"
)

type Resource struct {
	path      string
	authMan   *auth.Manager
	readerMan reader.IManager
}

func NewAdminReaderResource(basePath string,
	authMan *auth.Manager,
	readerMan reader.IManager) *Resource {
	return &Resource{
		path:      basePath,
		authMan:   authMan,
		readerMan: readerMan,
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
		r.Get("/", res.list)
		r.Get("/global/{globalTicketNumber}", res.byGlobalTicketNumber)
		r.Get("/photo/{photoKey}", res.photoByKey)
		r.Get("/{ticketNumber}", res.byTicketNumber)
		r.Get("/{ticketNumber}/photo", res.photo)
		r.Put("/{ticketNumber}/photo/rotate90", res.photoRotate90)
		r.Put("/{ticketNumber}/photo/rotate270", res.photoRotate270)
		r.Put("/{ticketNumber}", res.update)
		r.Put("/{ticketNumber}/approve", res.approve)
		r.Put("/{ticketNumber}/reject", res.reject)
		r.Put("/{ticketNumber}/renewal-registration", res.renewalRegistration)
		r.Post("/", res.create)
		r.Delete("/{ticketNumber}", res.delete)
	})

	return r
}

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
func generateBarcode(ticketNumber int64) (string, error) {
	// формируем 12-значную основу: "22001" + ticketNumber с ведущими нулями до 7 символов
	base := fmt.Sprintf("22001%07d", ticketNumber)

	if len(base) != 12 {
		return "", fmt.Errorf("invalid base length: %s", base)
	}

	var sumOdd, sumEven int
	for i, r := range base {
		digit, err := strconv.Atoi(string(r))
		if err != nil {
			return "", err
		}
		if i%2 == 0 {
			sumOdd += digit // чётные индексы
		} else {
			sumEven += digit // нечётные индексы
		}
	}

	checkDigit := 10 - (sumEven*3+sumOdd)%10
	if checkDigit == 10 {
		checkDigit = 0
	}

	return base + strconv.Itoa(checkDigit), nil
}

// userIdFromContext - id сотрудника из JWT-контекста запроса (для
// аудита изменений в reader-service, см. ReaderCreate/Update/.../
// RenewalRegistration); 0, если запрос выполнен без аутентификации
// сотрудника. В отличие от getUser не делает лишний поход в БД за
// Name/Username/Email - сам id уже лежит в контексте запроса.
func userIdFromContext(r *http.Request) int64 {
	v := r.Context().Value(auth.UserIDKey)
	if v == nil {
		return 0
	}
	return int64(v.(float64))
}
