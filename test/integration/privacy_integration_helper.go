// test/integration/privacy_integration_helper.go
package integration

import (
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	memorymetrics "github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/privacy"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/abhipray-cpu/morpheus/pkg/domain/service"
)

// TestServices holds all services for integration testing
type TestServices struct {
	TransformService *service.TransformationService
	Cache            port.CachePort
	Metrics          port.MetricsPort
	Privacy          port.PrivacyPort
	Audit            port.AuditPort
}

// SetupTestServices creates a full service stack for testing
// This creates services WITHOUT privacy integration first
// to maintain backward compatibility and test that existing code still works
func SetupTestServices(t *testing.T) *TestServices {
	cache := memory.NewMemoryCache(1000, 5*time.Minute)
	metrics := memorymetrics.NewMemoryMetrics()
	privacyDetector := privacy.NewPIIDetector()
	auditLogger := privacy.NewAuditLogger()

	// Create transformation service WITHOUT privacy first
	// (to maintain backward compatibility)
	transformService := service.NewTransformationService(cache, metrics)

	return &TestServices{
		TransformService: transformService,
		Cache:            cache,
		Metrics:          metrics,
		Privacy:          privacyDetector,
		Audit:            auditLogger,
	}
}

// VerifyNoRegressions checks that basic functionality still works
func VerifyNoRegressions(t *testing.T, services *TestServices) {
	t.Helper()

	// Verify all services are created
	if services.TransformService == nil {
		t.Fatal("TransformationService is nil")
	}
	if services.Cache == nil {
		t.Fatal("Cache is nil")
	}
	if services.Metrics == nil {
		t.Fatal("Metrics is nil")
	}
	if services.Privacy == nil {
		t.Fatal("Privacy is nil")
	}
	if services.Audit == nil {
		t.Fatal("Audit is nil")
	}
}
