package reader

import (
	"context"
	"time"

	readerModel "github.com/web-rabis/reader-client/model"
)

// librarianNameCacheTTL - имена библиотекарей в sso меняются исключительно
// редко (переименование сотрудника - событие, а не норма), поэтому TTL
// здесь на порядки больше, чем у остального дашборд-кеша (15 минут, см.
// reader.CachingManager).
const librarianNameCacheTTL = time.Hour

// EnrichedLibrarianAuditCounts - readerModel.LibrarianAuditCounts (сырой
// user_id из reader-сервиса) + Name, разрешённое через sso (см.
// Manager.librarianName). Embedding readerModel.AuditActionCounts
// повторяет уже готовую структуру из reader-client/model, не
// переопределяя Renewed/Updated/Rejected/Deleted заново.
type EnrichedLibrarianAuditCounts struct {
	UserId int64  `json:"userId"`
	Name   string `json:"name"`
	readerModel.AuditActionCounts
}

// EnrichedPeriodStats - readerModel.ReaderPeriodStats с заменённым (не
// добавленным) AuditByUser: одноимённое поле на внешнем уровне экранирует
// промотированное поле embedded-структуры и для доступа, и для
// json.Marshal - стандартное поведение Go, не трюк.
type EnrichedPeriodStats struct {
	readerModel.ReaderPeriodStats
	AuditByUser []EnrichedLibrarianAuditCounts `json:"auditByUser"`
}

// EnrichedReaderStatistics - см. IManager.DashboardStatistics.
type EnrichedReaderStatistics struct {
	Today     EnrichedPeriodStats `json:"today"`
	Yesterday EnrichedPeriodStats `json:"yesterday"`
	Week      EnrichedPeriodStats `json:"week"`
	Month     EnrichedPeriodStats `json:"month"`

	Overdue      int64                    `json:"overdue"`
	ExpiringSoon int64                    `json:"expiringSoon"`
	Daily        []readerModel.DailyCount `json:"daily"`
}

// LibrarianName - резолвит user_id в имя через sso (m.userMan), кешируя
// результат на librarianNameCacheTTL - в т.ч. пустой результат (ошибка
// или удалённый пользователь), чтобы не долбить sso повторно за тем же
// "не найдено" на каждый вызов дашборда. Экспортирован (часть IManager) -
// переиспользуется visit.Manager.DashboardStatistics для своего
// LibrarianVisitCounts (решение пользователя, 2026-12-15), чтобы не
// заводить второй независимый кеш имён библиотекарей.
func (m *Manager) LibrarianName(ctx context.Context, userId int64) string {
	m.librarianNameMu.Lock()
	if e, ok := m.librarianNameCache[userId]; ok && time.Now().Before(e.expiresAt) {
		m.librarianNameMu.Unlock()
		return e.name
	}
	m.librarianNameMu.Unlock()

	name := ""
	if u, err := m.userMan.ById(ctx, int(userId)); err == nil && u != nil {
		name = u.Name
	}

	m.librarianNameMu.Lock()
	m.librarianNameCache[userId] = librarianNameCacheEntry{name: name, expiresAt: time.Now().Add(librarianNameCacheTTL)}
	m.librarianNameMu.Unlock()

	return name
}

func (m *Manager) enrichPeriod(ctx context.Context, p readerModel.ReaderPeriodStats) EnrichedPeriodStats {
	// AuditByUser инициализируется пустым (не nil) срезом - без данных за
	// период (решение пользователя, 2026-12-07: типично для "today" в
	// начале суток) p.AuditByUser сам nil, и без этой инициализации поле
	// сериализовалось бы в JSON как null вместо [], на чём падал фронтенд
	// (Dashboard.tsx делает stats.auditByUser.length).
	enriched := EnrichedPeriodStats{ReaderPeriodStats: p, AuditByUser: []EnrichedLibrarianAuditCounts{}}
	for _, a := range p.AuditByUser {
		enriched.AuditByUser = append(enriched.AuditByUser, EnrichedLibrarianAuditCounts{
			UserId:            a.UserId,
			Name:              m.LibrarianName(ctx, a.UserId),
			AuditActionCounts: a.AuditActionCounts,
		})
	}
	return enriched
}

// DashboardStatistics - см. IManager.DashboardStatistics.
func (m *Manager) DashboardStatistics(ctx context.Context) (*EnrichedReaderStatistics, error) {
	stats, err := m.cl.ReaderStatistics(withTenant(ctx))
	if err != nil {
		return nil, err
	}
	return &EnrichedReaderStatistics{
		Today:        m.enrichPeriod(ctx, stats.Today),
		Yesterday:    m.enrichPeriod(ctx, stats.Yesterday),
		Week:         m.enrichPeriod(ctx, stats.Week),
		Month:        m.enrichPeriod(ctx, stats.Month),
		Overdue:      stats.Overdue,
		ExpiringSoon: stats.ExpiringSoon,
		Daily:        stats.Daily,
	}, nil
}
