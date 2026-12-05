package reader

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/web-rabis/reader-workstation-api/internal/manager/auth"
	"github.com/web-rabis/reader-workstation-api/internal/manager/user"

	readerCli "github.com/web-rabis/reader-client"
	readerClient "github.com/web-rabis/reader-client/client"
	readerModel "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-workstation-api/internal/storage"
)

const photoContentType = "image/jpeg"

var ErrPhotoNotFound = errors.New("reader has no photo")

// IManager — тонкая обёртка над reader-client: reader-workstation-api больше
// не читает таблицы читателей напрямую, а ходит за ними в сервис reader по
// gRPC (как это уже сделано для ebook/order/visit/dictionary). Байты фото
// reader-client не передаёт - сервис хранит только PhotoKey (ссылку на
// объект), сама загрузка/отдача байт идёт напрямую в Store (MinIO/S3).
type IManager interface {
	List(ctx context.Context, filter *readerModel.ReaderFilter, paging *readerModel.Paging) (int64, []*readerModel.Reader, error)
	ByTicketNumber(ctx context.Context, ticketNumber int64) (*readerModel.Reader, error)
	ByGlobalTicketNumber(ctx context.Context, globalTicketNumber int64) (*readerModel.Reader, error)
	ByBarcode(ctx context.Context, barcode string) (*readerModel.Reader, error)
	// userId - id сотрудника, выполняющего действие (для аудита в
	// reader-service).
	Create(ctx context.Context, reader *readerModel.Reader, photo []byte, userId int64) (int64, error)
	Update(ctx context.Context, reader *readerModel.Reader, photo []byte, userId int64) error
	Delete(ctx context.Context, ticketNumber, userId int64) error
	PhotoById(ctx context.Context, ticketNumber int64) ([]byte, error)
	// PhotoByKey отдаёт фото напрямую по ключу в Store, без похода в
	// reader-service за читателем (вызывающая сторона уже знает PhotoKey,
	// например из ранее полученного Reader).
	PhotoByKey(ctx context.Context, photoKey string) ([]byte, error)
	UploadPhoto(ctx context.Context, ticketNumber int64, photo []byte, userId int64) error
	Approve(ctx context.Context, ticketNumber, userId int64) (*readerModel.ReaderApproveResult, error)
	Reject(ctx context.Context, ticketNumber, userId int64) (*readerModel.ReaderRejectResult, error)
	RenewalRegistration(ctx context.Context, ticketNumber int64, years, months, days int, userId int64) error
	// DashboardStatistics - для главного dashboard'а (решение пользователя,
	// 2026-12-08). Называется не Statistics, чтобы не путать с
	// visit.Manager.Statistics (today/inHall - другая сущность).
	// EnrichedReaderStatistics (см. dashboard.go), а не reader-client'овский
	// readerModel.ReaderStatistics напрямую - AuditByUser там обогащён
	// именем библиотекаря (reader-сервис отдаёт только user_id, см.
	// комментарий у reader.LibrarianAuditCounts в reader-client/model -
	// решение пользователя, 2026-12-15: reader не должен ходить в другие
	// сервисы, обогащение через sso делает именно reader-workstation-api).
	DashboardStatistics(ctx context.Context) (*EnrichedReaderStatistics, error)
	// LibrarianName - см. Manager.LibrarianName. Часть интерфейса, чтобы
	// visit.Manager (которому передаётся reader.IManager, а не конкретный
	// *Manager) мог переиспользовать тот же кеш имён библиотекарей для
	// своего LibrarianVisitCounts.
	LibrarianName(ctx context.Context, userId int64) string
}

type Manager struct {
	cl             readerClient.ReaderService
	storage        storage.Store
	pendingStorage storage.Store
	userMan        *user.Manager

	// librarianNameMu/librarianNameCache - см. librarianName: имена
	// библиотекарей меняются исключительно редко, поэтому кешируем их
	// отдельно (и намного дольше, часами, см. librarianNameCacheTTL) от
	// общего TTL-кеша дашборда (reader.CachingManager, 15 минут) - это
	// снижает число обращений к sso даже если внешний кеш почему-то не
	// сработал/отключён.
	librarianNameMu    sync.Mutex
	librarianNameCache map[int64]librarianNameCacheEntry
}

type librarianNameCacheEntry struct {
	name      string
	expiresAt time.Time
}

func NewManager(cl readerClient.ReaderService, store, pendingStore storage.Store, userMan *user.Manager) *Manager {
	return &Manager{
		cl:                 cl,
		storage:            store,
		pendingStorage:     pendingStore,
		userMan:            userMan,
		librarianNameCache: make(map[int64]librarianNameCacheEntry),
	}
}

func (m *Manager) List(ctx context.Context, filter *readerModel.ReaderFilter, paging *readerModel.Paging) (int64, []*readerModel.Reader, error) {
	return m.cl.ReaderList(withTenant(ctx), filter, paging)
}
func (m *Manager) ByTicketNumber(ctx context.Context, ticketNumber int64) (*readerModel.Reader, error) {
	return m.cl.ReaderByTicketNumber(withTenant(ctx), ticketNumber)
}
func (m *Manager) ByGlobalTicketNumber(ctx context.Context, globalTicketNumber int64) (*readerModel.Reader, error) {
	return m.cl.ReaderByGlobalTicketNumber(withTenant(ctx), globalTicketNumber)
}
func (m *Manager) ByBarcode(ctx context.Context, barcode string) (*readerModel.Reader, error) {
	return m.cl.ReaderByBarcode(withTenant(ctx), barcode)
}

func (m *Manager) Create(ctx context.Context, reader *readerModel.Reader, photo []byte, userId int64) (int64, error) {
	if len(photo) > 0 {
		key := uuid.NewString() + ".jpg"
		if err := m.storage.Upload(ctx, key, photo, photoContentType); err != nil {
			return 0, err
		}
		reader.PhotoKey = key
	}
	return m.cl.ReaderCreate(withTenant(ctx), reader, userId)
}
func (m *Manager) Delete(ctx context.Context, ticketNumber, userId int64) error {
	return m.cl.ReaderDelete(withTenant(ctx), ticketNumber, userId)
}

// Update - reader тут уже загружен вызывающим слоем (res.readerMan.ByTicketNumber)
// и несёт свой текущий PhotoKey, поэтому при замене фото переиспользуем тот
// же key (перезаписываем объект в Store), а не плодим новые ключи на
// каждое обновление читателя.
func (m *Manager) Update(ctx context.Context, reader *readerModel.Reader, photo []byte, userId int64) error {
	if len(photo) > 0 {
		key := reader.PhotoKey
		if key == "" {
			key = uuid.NewString() + ".jpg"
			reader.PhotoKey = key
		}
		if err := m.storage.Upload(ctx, key, photo, photoContentType); err != nil {
			return err
		}
	}
	return m.cl.ReaderUpdate(withTenant(ctx), reader, userId)
}
func (m *Manager) PhotoById(ctx context.Context, ticketNumber int64) ([]byte, error) {
	reader_, err := m.cl.ReaderByTicketNumber(withTenant(ctx), ticketNumber)
	if err != nil {
		return nil, err
	}
	if reader_.PhotoKey == "" {
		return nil, ErrPhotoNotFound
	}
	return m.photoByKey(ctx, reader_.PhotoKey)
}

func (m *Manager) PhotoByKey(ctx context.Context, photoKey string) ([]byte, error) {
	if photoKey == "" {
		return nil, ErrPhotoNotFound
	}
	return m.photoByKey(ctx, photoKey)
}

// photoByKey - до одобрения фото заявки лежит только в pendingStorage (см.
// Approve), поэтому если его нет в постоянном storage, пробуем там. Это
// нужно, чтобы библиотекарь мог посмотреть фото заявителя ещё до
// одобрения заявки.
func (m *Manager) photoByKey(ctx context.Context, photoKey string) ([]byte, error) {
	photo, err := m.storage.Download(ctx, photoKey)
	if err == nil {
		return photo, nil
	}
	return m.pendingStorage.Download(ctx, photoKey)
}

// UploadPhoto - используется для поворота уже загруженного фото (см.
// photoRotate90/270): новый key не нужен - объект в Store перезаписывается
// по тому же PhotoKey, поэтому поход в reader-service (ReaderUpdate) нужен
// только один раз, если у читателя ещё не было фото вовсе.
func (m *Manager) UploadPhoto(ctx context.Context, ticketNumber int64, photo []byte, userId int64) error {
	reader_, err := m.cl.ReaderByTicketNumber(withTenant(ctx), ticketNumber)
	if err != nil {
		return err
	}
	if reader_.PhotoKey == "" {
		reader_.PhotoKey = uuid.NewString() + ".jpg"
		if err := m.storage.Upload(ctx, reader_.PhotoKey, photo, photoContentType); err != nil {
			return err
		}
		return m.cl.ReaderUpdate(withTenant(ctx), reader_, userId)
	}
	return m.storage.Upload(ctx, reader_.PhotoKey, photo, photoContentType)
}

// Approve - фото заявки до одобрения лежит в pendingStorage
// (reader-registration-api грузит его туда же, см. internal/storage там) -
// он не должен засоряться фото заявок, которые отклонили или вовсе
// бросили на середине. Поэтому при одобрении копируем фото тем же
// PhotoKey в постоянный storage; PhotoKey у читателя при этом не
// меняется (reader не трогает его на Approve).
func (m *Manager) Approve(ctx context.Context, ticketNumber, userId int64) (*readerModel.ReaderApproveResult, error) {
	ctx = withTenant(ctx)
	reader_, err := m.cl.ReaderByTicketNumber(ctx, ticketNumber)
	if err != nil {
		return nil, err
	}
	result, err := m.cl.ReaderApprove(ctx, ticketNumber, userId)
	if err != nil {
		return nil, err
	}
	if result.AlreadyProcessed {
		// Кто-то другой уже одобрил/отклонил/удалил эту заявку раньше нас
		// (см. reader.Manager.Approve/readerApproveSql - защита от
		// двойного одобрения, решение пользователя, 2026-12-15) - фото
		// уже скопировано той, первой, попыткой (если вообще копировалось),
		// повторно копировать/удалять из pendingStorage не нужно и
		// небезопасно (second-ным запросом можно стереть уже
		// отредактированный результат первого).
		return result, nil
	}
	if reader_.PhotoKey != "" {
		photo, err := m.pendingStorage.Download(ctx, reader_.PhotoKey)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				// Фото во временном бакете уже нет (например, Approve
				// повторно вызван после того, как его уже скопировали и
				// удалили оттуда прошлым прогоном) - не фатально для
				// одобрения заявки, просто нечего копировать.
				log.Printf("[WARN] pending photo %q not found on approve, skipping copy", reader_.PhotoKey)
				return result, nil
			}
			return nil, err
		}
		if err := m.storage.Upload(ctx, reader_.PhotoKey, photo, photoContentType); err != nil {
			return nil, err
		}
		// Заявка уже одобрена и фото надёжно скопировано выше - ошибку
		// удаления из pendingStorage не считаем фатальной для Approve,
		// просто не даём освободить место (не страшно, бакет временный).
		if err := m.pendingStorage.Delete(ctx, reader_.PhotoKey); err != nil {
			log.Printf("[WARN] failed to delete pending photo %q after approve: %v", reader_.PhotoKey, err)
		}
	}
	return result, nil
}

// Reject - отклонённая заявка в постоянный storage не копируется (см.
// Approve), поэтому её фото из pendingStorage просто удаляем - дальше
// оно уже не нужно. result.AlreadyProcessed - см. result.Status: если
// кто-то другой успел обработать заявку первым (защита от гонки, решение
// пользователя, 2026-12-15), пробовать удалить её pending-фото всё равно
// безопасно (не фатально, если его уже нет - см. лог ниже).
func (m *Manager) Reject(ctx context.Context, ticketNumber, userId int64) (*readerModel.ReaderRejectResult, error) {
	ctx = withTenant(ctx)
	reader_, err := m.cl.ReaderByTicketNumber(ctx, ticketNumber)
	if err != nil {
		return nil, err
	}
	result, err := m.cl.ReaderReject(ctx, ticketNumber, userId)
	if err != nil {
		return nil, err
	}
	if reader_.PhotoKey != "" {
		if err := m.pendingStorage.Delete(ctx, reader_.PhotoKey); err != nil {
			log.Printf("[WARN] failed to delete pending photo %q after reject: %v", reader_.PhotoKey, err)
		}
	}
	return result, nil
}
func (m *Manager) RenewalRegistration(ctx context.Context, ticketNumber int64, years, months, days int, userId int64) error {
	return m.cl.ReaderRenewalRegistration(withTenant(ctx), ticketNumber, years, months, days, userId)
}
func withTenant(ctx context.Context) context.Context {
	return readerCli.WithTenant(ctx,
		int64(ctx.Value(auth.LibraryIDKey).(float64)),
		int64(ctx.Value(auth.BranchIDKey).(float64)),
		int64(ctx.Value(auth.DepartmentIDKey).(float64)),
	)
}
