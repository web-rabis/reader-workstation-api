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
type ReaderPeriodStats struct {
	Total       int64         `json:"total"`
	Online      int64         `json:"online"`
	ByLibrarian int64         `json:"byLibrarian"`
	ByGender    []GenderCount `json:"byGender"`
	ByAge       []AgeCount    `json:"byAge"`
}
type HourCount struct {
	Hour  int32 `json:"hour"`
	Count int64 `json:"count"`
}
type VisitPeriodStats struct {
	Total    int64         `json:"total"`
	ByGender []GenderCount `json:"byGender"`
	ByAge    []AgeCount    `json:"byAge"`

	AvgDurationMinutes float64     `json:"avgDurationMinutes"`
	ByHour             []HourCount `json:"byHour"`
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
	}
}
func hourCountListFromProto(l []*protobuf.HourCount) []HourCount {
	result := make([]HourCount, len(l))
	for i, v := range l {
		result[i] = HourCount{Hour: v.Hour, Count: v.Count}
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
