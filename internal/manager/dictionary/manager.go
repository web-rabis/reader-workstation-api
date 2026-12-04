package dictionary

import (
	"context"
	"errors"

	readerClient "github.com/web-rabis/reader-client/client"
	readerModel "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-workstation-api/internal/storage"
)

var ErrPhotoNotFound = errors.New("type card has no such photo")

type IManager interface {
	AcademicDegreeList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	CitizenshipList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	EducationList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	FacultyList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	InstitutionList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	NationalityList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	SexList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	SocialStatusList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.SocialStatus, error)
	SpecialityList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error)
	TypeCardList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.TypeCard, error)
	TypeCardById(ctx context.Context, id int64) (*readerModel.TypeCard, error)
	// TypeCardPhotoByKey отдаёт фото типа карты (или его титульное фото) по
	// ключу в Store - вызывающая сторона уже знает PhotoKey/TitlePhotoKey,
	// например из ранее полученного TypeCard, и сама решает, какой из двух
	// передать.
	TypeCardPhotoByKey(ctx context.Context, photoKey string) ([]byte, error)
}
type Manager struct {
	dictClient readerClient.DictionaryService
	storage    storage.Store
}

func NewManager(dictClient readerClient.DictionaryService, store storage.Store) *Manager {
	return &Manager{
		dictClient: dictClient,
		storage:    store,
	}
}

func (m *Manager) AcademicDegreeList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.AcademicDegreeList(ctx, paging)
}
func (m *Manager) CitizenshipList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.CitizenshipList(ctx, paging)
}
func (m *Manager) EducationList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.EducationList(ctx, paging)
}
func (m *Manager) FacultyList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.FacultyList(ctx, paging)
}
func (m *Manager) InstitutionList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.InstitutionList(ctx, paging)
}
func (m *Manager) NationalityList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.NationalityList(ctx, paging)
}
func (m *Manager) SexList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.SexList(ctx, paging)
}
func (m *Manager) SocialStatusList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.SocialStatus, error) {
	return m.dictClient.SocialStatusList(ctx, paging)
}
func (m *Manager) SpecialityList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.Dictionary, error) {
	return m.dictClient.SpecialityList(ctx, paging)
}
func (m *Manager) TypeCardList(ctx context.Context, paging *readerModel.Paging) (int64, []*readerModel.TypeCard, error) {
	return m.dictClient.TypeCardList(ctx, paging)
}
func (m *Manager) TypeCardById(ctx context.Context, id int64) (*readerModel.TypeCard, error) {
	return m.dictClient.TypeCardById(ctx, id)
}
func (m *Manager) TypeCardPhotoByKey(ctx context.Context, photoKey string) ([]byte, error) {
	if photoKey == "" {
		return nil, ErrPhotoNotFound
	}
	return m.storage.Download(ctx, photoKey)
}
