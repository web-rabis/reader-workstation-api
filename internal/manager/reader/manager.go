package reader

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/web-rabis/reader-workstation-api/internal/manager/auth"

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
	Reject(ctx context.Context, ticketNumber, userId int64) error
	RenewalRegistration(ctx context.Context, ticketNumber int64, years, months, days int, userId int64) error
}

type Manager struct {
	cl      readerClient.ReaderService
	storage storage.Store
}

func NewManager(cl readerClient.ReaderService, store storage.Store) *Manager {
	return &Manager{cl: cl, storage: store}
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
	return m.storage.Download(ctx, reader_.PhotoKey)
}

func (m *Manager) PhotoByKey(ctx context.Context, photoKey string) ([]byte, error) {
	if photoKey == "" {
		return nil, ErrPhotoNotFound
	}
	return m.storage.Download(ctx, photoKey)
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
func (m *Manager) Approve(ctx context.Context, ticketNumber, userId int64) (*readerModel.ReaderApproveResult, error) {
	return m.cl.ReaderApprove(withTenant(ctx), ticketNumber, userId)
}
func (m *Manager) Reject(ctx context.Context, ticketNumber, userId int64) error {
	return m.cl.ReaderReject(withTenant(ctx), ticketNumber, userId)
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
