package visit

import (
	"context"
	"sync"
	"time"

	readerModel "github.com/web-rabis/reader-client/model"
)

// dashboardCacheTTL - см. reader.CachingManager.dashboardCacheTTL (тот же
// выбор TTL и то же обоснование).
const dashboardCacheTTL = time.Minute

// CachingManager - декоратор над IManager, кеширующий в памяти только
// DashboardStatistics (см. reader.CachingManager - тот же приём); CheckIn/
// CheckOut/List и прочие методы остаются без кеша, проксируются через
// встраивание IManager.
type CachingManager struct {
	IManager

	mu        sync.Mutex
	cached    *readerModel.VisitStatistics
	expiresAt time.Time
}

func NewCachingManager(next IManager) *CachingManager {
	return &CachingManager{IManager: next}
}

func (c *CachingManager) DashboardStatistics(ctx context.Context) (*readerModel.VisitStatistics, error) {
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
