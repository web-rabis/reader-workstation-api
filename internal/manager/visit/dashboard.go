package visit

import (
	"context"

	readerModel "github.com/web-rabis/reader-client/model"
)

// EnrichedLibrarianVisitCounts - readerModel.LibrarianVisitCounts (сырой
// user_id из reader-сервиса) + Name, разрешённое через sso - см.
// reader.Manager.LibrarianName (переиспользуем тот же кеш имён
// библиотекарей через m.readerMan, а не заводим отдельный - решение
// пользователя, 2026-12-15).
type EnrichedLibrarianVisitCounts struct {
	UserId int64  `json:"userId"`
	Name   string `json:"name"`
	readerModel.LibrarianVisitCounts
}

// EnrichedPeriodStats - readerModel.VisitPeriodStats с заменённым (не
// добавленным) ByUser - см. тот же приём у reader.EnrichedPeriodStats.
type EnrichedPeriodStats struct {
	readerModel.VisitPeriodStats
	ByUser []EnrichedLibrarianVisitCounts `json:"byUser"`
}

// EnrichedVisitStatistics - см. IManager.DashboardStatistics.
type EnrichedVisitStatistics struct {
	Today     EnrichedPeriodStats `json:"today"`
	Yesterday EnrichedPeriodStats `json:"yesterday"`
	Week      EnrichedPeriodStats `json:"week"`
	Month     EnrichedPeriodStats `json:"month"`

	Daily []readerModel.DailyCount `json:"daily"`
}

func (m *Manager) enrichPeriod(ctx context.Context, p readerModel.VisitPeriodStats) EnrichedPeriodStats {
	// ByUser инициализируется пустым (не nil) срезом - см. тот же приём и
	// обоснование у reader.enrichPeriod (решение пользователя,
	// 2026-12-07).
	enriched := EnrichedPeriodStats{VisitPeriodStats: p, ByUser: []EnrichedLibrarianVisitCounts{}}
	for _, u := range p.ByUser {
		enriched.ByUser = append(enriched.ByUser, EnrichedLibrarianVisitCounts{
			UserId:               u.UserId,
			Name:                 m.readerMan.LibrarianName(ctx, u.UserId),
			LibrarianVisitCounts: u,
		})
	}
	return enriched
}

// DashboardStatistics - см. IManager.DashboardStatistics.
func (m *Manager) DashboardStatistics(ctx context.Context) (*EnrichedVisitStatistics, error) {
	stats, err := m.visitCl.VisitStatistics(withTenant(ctx))
	if err != nil {
		return nil, err
	}
	return &EnrichedVisitStatistics{
		Today:     m.enrichPeriod(ctx, stats.Today),
		Yesterday: m.enrichPeriod(ctx, stats.Yesterday),
		Week:      m.enrichPeriod(ctx, stats.Week),
		Month:     m.enrichPeriod(ctx, stats.Month),
		Daily:     stats.Daily,
	}, nil
}
