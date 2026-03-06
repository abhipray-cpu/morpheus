package multilevel

import (
	"context"
	"time"
)

// promoteToL1 asynchronously promotes an L2 cache hit to L1
// This helps optimize cache performance by moving frequently accessed items up
func (mlc *MultiLevelCache) promoteToL1(key string, value any) {
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()

		_ = mlc.l1.Set(bgCtx, key, value, mlc.promotionTTL)

		mlc.statsLock.Lock()
		mlc.promotions++
		mlc.statsLock.Unlock()
	}()
}
