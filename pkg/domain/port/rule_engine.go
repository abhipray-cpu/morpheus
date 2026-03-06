// pkg/domain/port/rule_engine.go
package port

import "context"

type RuleEnginePort interface {
	// Compile takes rule definitions and returns compiled rules
	Compile(ctx context.Context, rules []string) error

	// Evaluate takes data, applies matching rules and transformations, returns modified data and matched rule names
	Evaluate(ctx context.Context, data map[string]any) (map[string]any, []string, error)

	// GetStats returns engine statistics
	GetStats() *RuleEngineStats
}

type RuleEngineStats struct {
	CompiledRulesCount int64
	EvaluatedCount     int64
	CacheHitRate       float64
}
