package reader

import (
	"context"
	"sync"
	"time"

	readerModel "github.com/web-rabis/reader-client/model"
)

// dashboardCacheTTL - окна Yesterday/Week/Month скользящие и упираются в
// "сейчас" (см. reader.Manager.Statistics), так что меняется в них на
// самом деле только сегодняшняя активность - вчерашние и более старые дни
// внутри окна уже зафиксированы и не пересчитываются. Отсюда и TTL: не
// секунды ради точности до текущей минуты, а 15 минут ради заметного
// снижения нагрузки на reader-service - для отчётного дашборда это всё
// ещё практически реальное время.
const dashboardCacheTTL = 15 * time.Minute

// CachingManager - декоратор над IManager, кеширующий в памяти только
// DashboardStatistics (единственный тяжёлый агрегирующий метод в этом
// интерфейсе, дёргающий reader-service на каждый дашборд); остальные
// методы (CRUD читателей) проксируются как есть через встраивание
// IManager - кешировать их нельзя, это не справочники.
type CachingManager struct {
	IManager

	mu        sync.Mutex
	cached    *readerModel.ReaderStatistics
	expiresAt time.Time
}

func NewCachingManager(next IManager) *CachingManager {
	return &CachingManager{IManager: next}
}

func (c *CachingManager) DashboardStatistics(ctx context.Context) (*readerModel.ReaderStatistics, error) {
	c.mu.Lock()
	if c.cached != nil && time.Now().Before(c.expiresAt) {
		defer c.mu.Unlock()
		return c.cached, nil
	}
	c.mu.Unlock()

	stats, err := c.IManager.DashboardStatistics(ctx)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.cached = stats
	c.expiresAt = time.Now().Add(dashboardCacheTTL)
	c.mu.Unlock()

	return stats, nil
}

var _ IManager = (*CachingManager)(nil)
