package model

import "github.com/web-rabis/reader-client/protobuf"

// Статистика для dashboard'а reader-workstation (решение пользователя,
// 2026-12-08) - см. protobuf.StatisticsRequest. Три скользящих периода
// (последние 24ч/7д/30д, см. reader-сервис), а не календарные
// сутки/неделя/месяц.

type GenderCount struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}
type AgeCount struct {
	Bucket string `json:"bucket"`
	Count  int64  `json:"count"`
}

// AuditActionCounts/LibrarianAuditCounts - действия библиотекарей
// (reader_audit): перерегистрация/редактирование/отклонение/удаление.
// UserId - сырой id из sso, без имени - reader не резолвит его, это
// делает reader-workstation-api (см. его manager/reader, где к этому
// добавляется обогащение через sso-client).
type AuditActionCounts struct {
	Created  int64 `json:"created"`
	Approved int64 `json:"approved"`
	Renewed  int64 `json:"renewed"`
	Updated  int64 `json:"updated"`
	Rejected int64 `json:"rejected"`
	Deleted  int64 `json:"deleted"`
}
type LibrarianAuditCounts struct {
	UserId int64 `json:"userId"`
	AuditActionCounts
}
type ReaderPeriodStats struct {
	Total       int64         `json:"total"`
	Online      int64         `json:"online"`
	ByLibrarian int64         `json:"byLibrarian"`
	ByGender    []GenderCount `json:"byGender"`
	ByAge       []AgeCount    `json:"byAge"`

	Audit       AuditActionCounts      `json:"audit"`
	AuditByUser []LibrarianAuditCounts `json:"auditByUser"`
}
type HourCount struct {
	Hour  int32 `json:"hour"`
	Count int64 `json:"count"`
}

// LibrarianVisitCounts - см. reader-сервисный visit.LibrarianVisitCounts:
// кто оформил вход/выход, сырой user_id без имени.
type LibrarianVisitCounts struct {
	UserId     int64 `json:"userId"`
	CheckedIn  int64 `json:"checkedIn"`
	CheckedOut int64 `json:"checkedOut"`
}
type VisitPeriodStats struct {
	Total    int64         `json:"total"`
	ByGender []GenderCount `json:"byGender"`
	ByAge    []AgeCount    `json:"byAge"`

	AvgDurationMinutes float64                `json:"avgDurationMinutes"`
	ByHour             []HourCount            `json:"byHour"`
	ByUser             []LibrarianVisitCounts `json:"byUser"`
}
type DailyCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}
type ReaderStatistics struct {
	Today     ReaderPeriodStats `json:"today"`
	Yesterday ReaderPeriodStats `json:"yesterday"`
	Week      ReaderPeriodStats `json:"week"`
	Month     ReaderPeriodStats `json:"month"`

	Overdue      int64        `json:"overdue"`
	ExpiringSoon int64        `json:"expiringSoon"`
	Daily        []DailyCount `json:"daily"`
}
type VisitStatistics struct {
	Today     VisitPeriodStats `json:"today"`
	Yesterday VisitPeriodStats `json:"yesterday"`
	Week      VisitPeriodStats `json:"week"`
	Month     VisitPeriodStats `json:"month"`

	Daily []DailyCount `json:"daily"`
}

func genderCountListFromProto(l []*protobuf.GenderCount) []GenderCount {
	result := make([]GenderCount, len(l))
	for i, v := range l {
		result[i] = GenderCount{Id: v.Id, Name: v.Name, Count: v.Count}
	}
	return result
}
func ageCountListFromProto(l []*protobuf.AgeCount) []AgeCount {
	result := make([]AgeCount, len(l))
	for i, v := range l {
		result[i] = AgeCount{Bucket: v.Bucket, Count: v.Count}
	}
	return result
}
func auditActionCountsFromProto(p *protobuf.AuditActionCounts) AuditActionCounts {
	if p == nil {
		return AuditActionCounts{}
	}
	return AuditActionCounts{
		Created: p.Created, Approved: p.Approved, Renewed: p.Renewed,
		Updated: p.Updated, Rejected: p.Rejected, Deleted: p.Deleted,
	}
}
func librarianAuditCountsListFromProto(l []*protobuf.LibrarianAuditCounts) []LibrarianAuditCounts {
	result := make([]LibrarianAuditCounts, len(l))
	for i, v := range l {
		result[i] = LibrarianAuditCounts{UserId: v.UserId, AuditActionCounts: auditActionCountsFromProto(v.Counts)}
	}
	return result
}
func readerPeriodStatsFromProto(p *protobuf.ReaderPeriodStats) ReaderPeriodStats {
	if p == nil {
		return ReaderPeriodStats{}
	}
	return ReaderPeriodStats{
		Total:       p.Total,
		Online:      p.Online,
		ByLibrarian: p.ByLibrarian,
		ByGender:    genderCountListFromProto(p.ByGender),
		ByAge:       ageCountListFromProto(p.ByAge),
		Audit:       auditActionCountsFromProto(p.Audit),
		AuditByUser: librarianAuditCountsListFromProto(p.AuditByUser),
	}
}
func hourCountListFromProto(l []*protobuf.HourCount) []HourCount {
	result := make([]HourCount, len(l))
	for i, v := range l {
		result[i] = HourCount{Hour: v.Hour, Count: v.Count}
	}
	return result
}
func librarianVisitCountsListFromProto(l []*protobuf.LibrarianVisitCounts) []LibrarianVisitCounts {
	result := make([]LibrarianVisitCounts, len(l))
	for i, v := range l {
		result[i] = LibrarianVisitCounts{UserId: v.UserId, CheckedIn: v.CheckedIn, CheckedOut: v.CheckedOut}
	}
	return result
}
func visitPeriodStatsFromProto(p *protobuf.VisitPeriodStats) VisitPeriodStats {
	if p == nil {
		return VisitPeriodStats{}
	}
	return VisitPeriodStats{
		Total:              p.Total,
		ByGender:           genderCountListFromProto(p.ByGender),
		ByAge:              ageCountListFromProto(p.ByAge),
		AvgDurationMinutes: p.AvgDurationMinutes,
		ByHour:             hourCountListFromProto(p.ByHour),
		ByUser:             librarianVisitCountsListFromProto(p.ByUser),
	}
}
func dailyCountListFromProto(l []*protobuf.DailyCount) []DailyCount {
	result := make([]DailyCount, len(l))
	for i, v := range l {
		result[i] = DailyCount{Date: v.Date, Count: v.Count}
	}
	return result
}
func ReaderStatisticsFromProto(r *protobuf.ReaderStatisticsResponse) *ReaderStatistics {
	if r == nil {
		return nil
	}
	return &ReaderStatistics{
		Today:        readerPeriodStatsFromProto(r.Today),
		Yesterday:    readerPeriodStatsFromProto(r.Yesterday),
		Week:         readerPeriodStatsFromProto(r.Week),
		Month:        readerPeriodStatsFromProto(r.Month),
		Overdue:      r.Overdue,
		ExpiringSoon: r.ExpiringSoon,
		Daily:        dailyCountListFromProto(r.Daily),
	}
}
func VisitStatisticsFromProto(r *protobuf.VisitStatisticsResponse) *VisitStatistics {
	if r == nil {
		return nil
	}
	return &VisitStatistics{
		Today:     visitPeriodStatsFromProto(r.Today),
		Yesterday: visitPeriodStatsFromProto(r.Yesterday),
		Week:      visitPeriodStatsFromProto(r.Week),
		Month:     visitPeriodStatsFromProto(r.Month),
		Daily:     dailyCountListFromProto(r.Daily),
	}
}
