package dto

import (
	"errors"
	"strings"
	"time"

	reader "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-workstation-api/internal/utils"
)

type UpdateReaderRequest struct {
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
	ReadersHall    string `json:"readersHall,omitempty"`
	IsEmployee     bool   `json:"isEmployee,omitempty"`
}

func (r *UpdateReaderRequest) Reader(reader_ *reader.Reader) (*reader.Reader, error) {
	birthDate, err := time.Parse("2006-01-02", r.BirthDate)
	if err != nil {
		return nil, err
	}
	birthDateYear := int32(birthDate.Year())
	finalReader := &reader.Reader{
		TicketNumber:       reader_.TicketNumber,
		RFIDTag:            reader_.RFIDTag,
		RegistrationDate:   reader_.RegistrationDate,
		ReregistrationDate: reader_.ReregistrationDate,
		LastVisitDate:      reader_.LastVisitDate,
		CorrectionDate:     reader_.CorrectionDate,
		ExpirationDate:     reader_.ExpirationDate,
		Barcode:            r.BarCode,
		ReadersHall:        r.ReadersHall,
		LibraryId:          reader_.LibraryId,
		BranchId:           reader_.BranchId,
		PhotoKey:           reader_.PhotoKey,
		Iin:                r.Iin,
		Firstname:          r.Firstname,
		Middlename:         r.Middlename,
		Lastname:           r.Lastname,
		BirthDateYear:      &birthDateYear,
		Address:            r.Address,
		Email:              r.Email,
		Phone:              r.Phone,
		WorkPhone:          r.WorkPhone,
		PlaceEmployment:    r.WorkPlace,
		Position:           r.Position,
		Course:             r.Course,
		Note:               reader_.Note,
		Status:             status(r.Status, reader_.Status),
		BirthDate:          &birthDate,

		TypeCard:       typeCardPtr(r.TypeCard),
		Faculty:        dictPtr(r.Faculty),
		AcademicDegree: dictPtr(r.AcademicDegree),
		Institution:    dictPtr(r.Institution),
		Education:      dictPtr(r.Education),
		Speciality:     dictPtr(r.Speciality),
		Nationality:    dictPtr(r.Nationality),
		SocialStatus:   socialStatusPtr(r.SocialStatus),
		Sex:            dictPtr(r.Sex),
		IsEmployee:     r.IsEmployee,
		Citizenship:    citizenshipPtr(r.Citizenship),
		DocumentNumber: r.DocumentNumber,
	}
	return finalReader, nil
}

// Validate - ИИН (с проверкой формата/контрольной суммы) обязателен
// только для граждан Казахстана (см. KazakhstanCitizenshipId в
// create.go) - для прочих необязателен, и вместо него используется
// DocumentNumber. До этого изменения (решение пользователя, 2026-12-07)
// Update вообще не валидировался (см. CreateReaderRequest.Validate для
// сравнения) - теперь валидация одинакова с Create в части ИИН/даты
// рождения.
func (r *UpdateReaderRequest) Validate() error {
	if r.BirthDate == "" {
		return errors.New("введите дату рождения")
	}
	birthDate, err := time.Parse("2006-01-02", r.BirthDate)
	if err != nil {
		return errors.New("неверный формат даты рождения")
	}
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

// status - запрос может явно сменить статус (например, аннулировать
// читателя через тот же update); если не указан - статус не трогаем.
func status(requested, existing string) string {
	if requested != "" {
		return requested
	}
	return existing
}

func dictPtr(id *int64) *reader.Dictionary {
	if id == nil || *id == 0 {
		return nil
	}
	return &reader.Dictionary{Id: *id}
}

func typeCardPtr(id *int64) *reader.TypeCard {
	if id == nil || *id == 0 {
		return nil
	}
	return &reader.TypeCard{Id: *id}
}

func socialStatusPtr(id *int64) *reader.SocialStatus {
	if id == nil || *id == 0 {
		return nil
	}
	return &reader.SocialStatus{Id: *id}
}
