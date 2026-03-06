package morpheus

import (
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// Option configures a Morpheus instance.
type Option func(*Morpheus)

// WithCache sets a cache port for caching transformation results.
//
//	m := morpheus.New(morpheus.WithCache(myCache))
func WithCache(cache port.CachePort) Option {
	return func(m *Morpheus) {
		m.cache = cache
	}
}

// WithMetrics sets a metrics port for recording transformation metrics.
//
//	m := morpheus.New(morpheus.WithMetrics(myMetrics))
func WithMetrics(metrics port.MetricsPort) Option {
	return func(m *Morpheus) {
		m.metrics = metrics
	}
}

// WithCacheTTL sets the default cache TTL for transformation results.
// Default is 5 minutes.
//
//	m := morpheus.New(morpheus.WithCacheTTL(10 * time.Minute))
func WithCacheTTL(ttl time.Duration) Option {
	return func(m *Morpheus) {
		m.cacheTTL = ttl
	}
}
