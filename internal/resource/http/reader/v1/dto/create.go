package dto

import (
	"errors"
	"strings"
	"time"

	reader "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-workstation-api/internal/utils"
)

// KazakhstanCitizenshipId - id Казахстана в справочнике d_citizenship
// reader-сервиса (вставлен первым в миграции, см.
// reader/migrations/000004_citizenship.up.sql, получает id=1 от
// bigserial) - должен совпадать с тем же значением там. ИИН обязателен
// только для этого гражданства (решение пользователя, 2026-12-07);
// Citizenship не указан (nil) - по умолчанию тоже считаем Казахстаном
// (подавляющее большинство читателей, нет смысла требовать явного
// выбора ради единственного практического случая - иностранца).
const KazakhstanCitizenshipId = 1

type CreateReaderRequest struct {
	TypeCard       *int64 `json:"typeCard,omitempty"`
	BarCode        string `json:"barCode,omitempty"`
	Iin            string `json:"iin,omitempty"`
	Citizenship    *int64 `json:"citizenship,omitempty"`
	DocumentNumber string `json:"documentNumber,omitempty"`
	Lastname       string `json:"lastname,omitempty"`
	Middlename     string `json:"middlename,omitempty"`
	Firstname      string `json:"firstname,omitempty"`
	BirthDate      string `json:"birthDate,omitempty"`
	Address        string `json:"address,omitempty"`
	Phone          string `json:"phone,omitempty"`
	Email          string `json:"email,omitempty"`
	Sex            *int64 `json:"sex,omitempty"`
	Nationality    *int64 `json:"nationality,omitempty"`
	Education      *int64 `json:"education,omitempty"`
	SocialStatus   *int64 `json:"socialStatus,omitempty"`
	Speciality     *int64 `json:"speciality,omitempty"`
	Institution    *int64 `json:"institution,omitempty"`
	Faculty        *int64 `json:"faculty,omitempty"`
	Course         string `json:"course,omitempty"`
	WorkPlace      string `json:"workPlace,omitempty"`
	Position       string `json:"position,omitempty"`
	WorkPhone      string `json:"workPhone,omitempty"`
	AcademicDegree *int64 `json:"academicDegree,omitempty"`
	Photo          string `json:"photo,omitempty"`
	Status         string `json:"status,omitempty"`
}

func (r *CreateReaderRequest) Reader() (*reader.Reader, error) {
	now := time.Now()
	birthDate, err := time.Parse("2006-01-02", r.BirthDate)
	if err != nil {
		return nil, err
	}
	birthDateYear := int32(birthDate.Year())
	finalReader := &reader.Reader{
		RegistrationDate: &now,
		ReadersHall:      "",
		Iin:              r.Iin,
		Firstname:        r.Firstname,
		Middlename:       r.Middlename,
		Lastname:         r.Lastname,
		BirthDateYear:    &birthDateYear,
		Address:          r.Address,
		Email:            r.Email,
		Phone:            r.Phone,
		WorkPhone:        r.WorkPhone,
		PlaceEmployment:  r.WorkPlace,
		Position:         r.Position,
		Course:           r.Course,
		Note:             "new-registration",
		BirthDate:        &birthDate,
		// Status "pending", а не "active" сразу (решение пользователя,
		// 2026-12-08): при прямом создании (библиотекарь, не онлайн-
		// регистрация) ExpirationDate никогда не проставлялась - её
		// выставляет только Approve (см. reader/internal/resource/grpc/
		// reader/resource.go ReaderApprove, expirationDate =
		// time.Now().AddDate(5,0,0)), через который "активные" читатели
		// сейчас создаются только при онлайн-регистрации. Переиспользуем
		// уже готовый Approve вместо дублирования этой логики здесь -
		// библиотекарь просто одобряет созданную заявку тем же действием,
		// что и для онлайн-заявок.
		Status:         "pending",
		TypeCard:       typeCardPtr(r.TypeCard),
		Faculty:        dictPtr(r.Faculty),
		AcademicDegree: dictPtr(r.AcademicDegree),
		Institution:    dictPtr(r.Institution),
		Education:      dictPtr(r.Education),
		Speciality:     dictPtr(r.Speciality),
		Nationality:    dictPtr(r.Nationality),
		SocialStatus:   socialStatusPtr(r.SocialStatus),
		Sex:            dictPtr(r.Sex),
		Citizenship:    citizenshipPtr(r.Citizenship),
		DocumentNumber: r.DocumentNumber,
	}
	return finalReader, nil
}

// isKazakhstan - true, если citizenship не указан (по умолчанию
// Казахстан) или явно указан как KazakhstanCitizenshipId.
func isKazakhstan(citizenship *int64) bool {
	return citizenship == nil || *citizenship == 0 || *citizenship == KazakhstanCitizenshipId
}

// citizenshipPtr - как dictPtr, но нулевой citizenship (не указан) не
// просто пропускается (nil), а подставляется Казахстаном - см. комментарий
// у KazakhstanCitizenshipId про поведение по умолчанию.
func citizenshipPtr(id *int64) *reader.Dictionary {
	if id == nil || *id == 0 {
		return &reader.Dictionary{Id: KazakhstanCitizenshipId}
	}
	return &reader.Dictionary{Id: *id}
}
func (r *CreateReaderRequest) Validate() error {
	if r.Photo == "" {
		return errors.New("загрузите фото")
	}
	if isKazakhstan(r.Citizenship) && r.Iin == "" {
		return errors.New("введите ИИН")
	}
	if r.BirthDate == "" {
		return errors.New("введите дату рождения")
	}
	if r.Lastname == "" {
		return errors.New("введите фамилию")
	}
	if r.Firstname == "" {
		return errors.New("введите имя")
	}
	if r.Sex == nil || *r.Sex == 0 {
		return errors.New("укажите пол")
	}
	if r.Nationality == nil || *r.Nationality == 0 {
		return errors.New("укажите национальность")
	}
	if r.Phone == "" {
		return errors.New("введите номер телефона")
	}
	if r.Email == "" {
		return errors.New("введите email")
	}
	if r.Address == "" {
		return errors.New("введите адрес")
	}
	birthDate, err := time.Parse("2006-01-02", r.BirthDate)
	if err != nil {
		return errors.New("неверный формат даты рождения")
	}
	// Формат/контрольная сумма ИИН проверяются только когда он вообще
	// обязателен (гражданство - Казахстан, см. isKazakhstan) - для
	// остальных граждан поле необязательно и может быть пустым.
	if isKazakhstan(r.Citizenship) {
		if len(strings.Trim(r.Iin, " ")) != 12 {
			return errors.New("иин неверный")
		}
		beginIin := birthDate.Format("060102")
		if beginIin != r.Iin[:6] {
			return errors.New("иин неверный.")
		}
		if !utils.ValidateIIN(r.Iin) {
			return errors.New("иин неверный..")
		}
	}
	return nil
}
