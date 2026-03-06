# Morpheus — Usage Guide

Complete guide for using the Morpheus data transformation library.

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Core Concepts](#core-concepts)
3. [Transformers](#transformers)
4. [Rule Engine](#rule-engine)
5. [Pipeline Orchestration](#pipeline-orchestration)
6. [Cache Adapters](#cache-adapters)
7. [Queue Adapters](#queue-adapters)
8. [PII Detection and Masking](#pii-detection-and-masking)
9. [Format Conversion](#format-conversion)
10. [Error Handling and Resilience](#error-handling-and-resilience)
11. [Observability](#observability)
12. [Production Best Practices](#production-best-practices)
13. [Troubleshooting](#troubleshooting)

---

## Quick Start

### Installation

```bash
go get github.com/abhipray-cpu/morpheus
```

### Top-Level API (Recommended)

One import, sensible defaults, all built-in transformers pre-loaded:

```go
package main

import (
    "context"
    "fmt"
    "github.com/abhipray-cpu/morpheus"
)

func main() {
    m := morpheus.New()

    // Single transform
    result, err := m.Transform("uppercase", "hello world")
    if err != nil {
        panic(err)
    }
    fmt.Println(result) // "HELLO WORLD"

    // Chain transforms
    result, err = m.TransformChain([]string{"trim", "uppercase"}, "  hello  ")
    fmt.Println(result) // "HELLO"

    // Detect PII
    ctx := context.Background()
    detections, err := m.DetectPII(ctx, map[string]any{
        "email": "john@example.com",
        "ssn":   "123-45-6789",
    })

    // Mask PII
    masked, err := m.MaskPII(ctx, map[string]any{
        "email": "john@example.com",
    })

    // Evaluate rules
    rules := []string{`
rule: high_value
conditions:
  - field: total
    operator: greater_than
    value: 1000
transformations:
  - field: priority
    transformer: set_value
    params:
      value: high
`}
    result, matched, err := m.EvaluateRules(ctx, rules, map[string]any{"total": 1500})
    fmt.Println(matched) // ["high_value"]

    // Format conversion
    yamlOut, err := m.Convert(ctx, `{"name":"Alice"}`, "json", "yaml")
    fmt.Println(yamlOut)

    // List all available transformers
    names := m.ListTransformers()
    fmt.Println(names) // [uppercase, lowercase, trim, ...]
}
```

### With Options

```go
import (
    "time"
    "github.com/abhipray-cpu/morpheus"
    "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
)

cache := memory.NewMemoryCache(1000, 5*time.Minute)
m := morpheus.New(
    morpheus.WithCache(cache),
    morpheus.WithCacheTTL(10*time.Minute),
)
```

---

## Core Concepts

### Ports and Adapters (Hexagonal Architecture)

Morpheus uses **ports** (interfaces) and **adapters** (implementations). Swap implementations without changing domain code:

```go
// Port — defined in pkg/domain/port/
type CachePort interface {
    Get(ctx context.Context, key string) (any, error)
    Set(ctx context.Context, key string, value any, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    Clear(ctx context.Context) error
    Close() error
}

// Adapter — implements the port
// memory.MemoryCache, redis.RedisCache, multi_level.MultiLevelCache
```

### Transformer Interface

Every transformer implements the same interface:

```go
type Transformer interface {
    Name() string
    Transform(ctx *TransformContext, input any) (any, error)
    Validate(input any) error
}
```

### TransformContext

Carries parameters and metadata between transformers:

```go
ctx := entity.NewTransformContext()
ctx.Set("amount", 10)
ctx.Set("format", "2006-01-02")

result, err := transformer.Transform(ctx, input)
```

> **Important**: `Transform()` takes `*entity.TransformContext`, not `context.Context`.

---

## Transformers

### Built-in Transformers by Category

| Category | Count | Transformers |
|---|---|---|
| String | 9 | uppercase, lowercase, trim, replace, split, join, pad, truncate, slug |
| Numeric | 5 | add, subtract, multiply, divide, round |
| Datetime | 5 | format_date, parse_date, add_duration, subtract_duration, days_between |
| Validation | 4 | validate_email, validate_url, validate_phone, validate_ip |
| Normalization | 4 | normalize_phone, normalize_email, normalize_name, normalize_address |
| Privacy | 4 | mask_email, mask_phone, hash, tokenize |
| Composition | 4 | chain, conditional, branch, set_value |
| Schema | 1 | schema_validate |
| Mapping | 3 | field_map, pick, omit |
| Aggregation | 6 | sum, avg, min, max, count, median |
| Utility | 5+ | flatten, unflatten, jsonpath, template, reverse |

### String Transformers

```go
import "github.com/abhipray-cpu/morpheus/pkg/domain/entity"

ctx := entity.NewTransformContext()

// uppercase
upper := entity.NewUpperCaseTransformer()
result, _ := upper.Transform(ctx, "hello") // "HELLO"

// lowercase
lower := entity.NewLowerCaseTransformer()
result, _ = lower.Transform(ctx, "HELLO") // "hello"

// trim
trim := entity.NewTrimTransformer()
result, _ = trim.Transform(ctx, "  hello  ") // "hello"

// replace
replaceCtx := entity.NewTransformContext()
replaceCtx.Set("old", "world")
replaceCtx.Set("new", "Go")
replace := entity.NewReplaceTransformer()
result, _ = replace.Transform(replaceCtx, "hello world") // "hello Go"

// slug
slug := entity.NewSlugTransformer()
result, _ = slug.Transform(entity.NewTransformContext(), "Hello World!") // "hello-world"
```

### Numeric Transformers

```go
ctx := entity.NewTransformContext()
ctx.Set("amount", 10)

add := entity.NewAddTransformer()
result, _ := add.Transform(ctx, 5) // 15

// round
roundCtx := entity.NewTransformContext()
roundCtx.Set("precision", 2)
round := entity.NewRoundTransformer()
result, _ = round.Transform(roundCtx, 3.14159) // 3.14
```

### Validation Transformers

```go
email := entity.NewEmailValidationTransformer()
_, err := email.Transform(entity.NewTransformContext(), "invalid-email")
// err != nil (validation failed)

_, err = email.Transform(entity.NewTransformContext(), "valid@example.com")
// err == nil (valid)
```

### Privacy Transformers

```go
mask := entity.NewMaskEmailTransformer()
result, _ := mask.Transform(entity.NewTransformContext(), "john@example.com")
// masked email output
```

### Transformer Registry

Register and retrieve transformers by name:

```go
registry := entity.NewTransformerRegistry()
registry.Register(entity.NewUpperCaseTransformer())
registry.Register(entity.NewTrimTransformer())

t, ok := registry.Get("uppercase")
if ok {
    result, _ := t.Transform(entity.NewTransformContext(), "hello")
}

// List all registered names
names := registry.List()
```

### Chained Transformers

Chain multiple transformers — output of each becomes input of the next:

```go
registry := entity.NewTransformerRegistry()
registry.Register(entity.NewTrimTransformer())
registry.Register(entity.NewUpperCaseTransformer())

chain := entity.NewChainTransformer(registry, []string{"trim", "uppercase"})
result, _ := chain.Transform(entity.NewTransformContext(), "  Hello World  ")
// "HELLO WORLD"
```

### Custom Transformers

Implement the `Transformer` interface:

```go
type TitleCaseTransformer struct{}

func (t *TitleCaseTransformer) Name() string { return "title_case" }

func (t *TitleCaseTransformer) Transform(ctx *entity.TransformContext, input any) (any, error) {
    str, ok := input.(string)
    if !ok {
        return nil, fmt.Errorf("expected string, got %T", input)
    }
    return strings.ToTitle(str), nil
}

func (t *TitleCaseTransformer) Validate(input any) error {
    if _, ok := input.(string); !ok {
        return fmt.Errorf("expected string, got %T", input)
    }
    return nil
}

// Register with the top-level API
m := morpheus.New()
m.RegisterTransformer(&TitleCaseTransformer{})
result, _ := m.Transform("title_case", "hello world")
```

---

## Rule Engine

### YAML Rule Format

```yaml
rule: vip_discount
conditions:
  - field: customer.tier
    operator: equals
    value: VIP
  - field: order.total
    operator: greater_than
    value: 1000
transformations:
  - field: order.discount
    transformer: set_value
    params:
      value: 0.15
```

**Field names**: `rule` (not `name`), `conditions`, `transformations` (not `actions`).

**Supported operators**: `equals`, `not_equals`, `greater_than`, `less_than`, `greater_than_or_equal`, `less_than_or_equal`, `contains`, `not_contains`, `starts_with`, `ends_with`, `regex`, `in`, `not_in`.

### Using the Rule Engine Directly

```go
import (
    "context"
    "github.com/abhipray-cpu/morpheus/pkg/adapter/rule"
    "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
)

cache := memory.NewMemoryCache(1000, 5*time.Minute)
engine := rule.NewRuleEngine(cache, nil)

rules := []string{`
rule: high_value_order
conditions:
  - field: total
    operator: greater_than
    value: 1000
transformations:
  - field: priority
    transformer: set_value
    params:
      value: high
`}

ctx := context.Background()
err := engine.Compile(ctx, rules)
if err != nil {
    panic(err)
}

result, matched, err := engine.Evaluate(ctx, map[string]any{"total": 1500})
// result["priority"] = "high"
// matched = ["high_value_order"]
```

### Via Top-Level API

```go
m := morpheus.New()
ctx := context.Background()

result, matched, err := m.EvaluateRules(ctx, rules, map[string]any{"total": 1500})
```

---

## Pipeline Orchestration

### DAG-Based Pipelines

Define multi-step pipelines where stages declare dependencies. Independent stages run in parallel:

```go
import (
    "github.com/abhipray-cpu/morpheus/pkg/domain/entity"
    "github.com/abhipray-cpu/morpheus/pkg/adapter/pipeline/orchestrator"
)

pipeline := entity.NewPipeline("order-processing").
    AddStage(entity.NewStage("validate", validateFn, nil)).
    AddStage(entity.NewStage("enrich", enrichFn, nil).DependsOn("validate")).
    AddStage(entity.NewStage("price", priceFn, nil).DependsOn("validate")).
    AddStage(entity.NewStage("process", processFn, nil).DependsOn("enrich", "price"))
```

Execution order (computed via topological sort):

```
Wave 1:  validate                (no dependencies)
Wave 2:  enrich, price           (parallel — both depend only on validate)
Wave 3:  process                 (waits for enrich AND price)
```

### Running a Pipeline

```go
orch := orchestrator.NewOrchestrator(nil) // optional metrics port
results, err := orch.Execute(ctx, pipeline)
```

---

## Cache Adapters

All cache adapters implement the same `CachePort` interface. Swap them without changing domain code.

### Memory Cache

```go
import "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"

cache := memory.NewMemoryCache(1000, 5*time.Minute) // maxSize, defaultTTL

cache.Set(ctx, "user:123", userData, time.Minute)
value, err := cache.Get(ctx, "user:123")
cache.Delete(ctx, "user:123")
cache.Clear(ctx)
```

### Redis Cache

```go
import rediscache "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/redis"

// From connection string
cache, err := rediscache.NewRedisCache("localhost:6379", 10*time.Minute)
```

#### Redis Cluster / Sentinel / Ring

All Redis adapters accept `redis.UniversalClient`:

```go
import (
    "github.com/redis/go-redis/v9"
    rediscache "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/redis"
)

// Standalone
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
cache := rediscache.NewRedisCacheFromClient(client, 10*time.Minute)

// Cluster
cluster := redis.NewClusterClient(&redis.ClusterOptions{
    Addrs: []string{"node1:6379", "node2:6379", "node3:6379"},
})
cache = rediscache.NewRedisCacheFromClient(cluster, 10*time.Minute)

// Sentinel (automatic failover)
failover := redis.NewFailoverClient(&redis.FailoverOptions{
    MasterName:    "mymaster",
    SentinelAddrs: []string{"sentinel1:26379", "sentinel2:26379"},
})
cache = rediscache.NewRedisCacheFromClient(failover, 10*time.Minute)

// Auto-detect via UniversalClient
universal := redis.NewUniversalClient(&redis.UniversalOptions{
    Addrs:      []string{"localhost:6379"},
    MasterName: "",
})
cache = rediscache.NewRedisCacheFromClient(universal, 10*time.Minute)
```

### Multi-Level Cache

```go
import "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/multi_level"

// Simple: L1 memory + L2 Redis
cache := multi_level.NewMultiLevelCache(memoryCache, redisCache)

// With per-level TTLs
cache := multi_level.NewMultiLevelCacheWithTTL(
    memoryCache, redisCache,
    1*time.Minute,  // L1 TTL
    1*time.Hour,    // L2 TTL
    5*time.Minute,  // promotion TTL
)
```

---

## Queue Adapters

### In-Memory Queue

```go
import "github.com/abhipray-cpu/morpheus/pkg/adapter/queue/memory"

queue := memory.NewMemoryQueue(config)

job := entity.NewJob("job-1", entity.PriorityHigh, payload)
queue.Enqueue(ctx, job)

job, err := queue.Dequeue(ctx)
```

### Redis Queue

```go
import redisqueue "github.com/abhipray-cpu/morpheus/pkg/adapter/queue/redis"

queue := redisqueue.NewRedisQueue(config)
queue.Start(ctx)
defer queue.Stop(ctx)
```

### Priority Queuing

Jobs with higher priority are dequeued first:

```go
queue.Enqueue(ctx, entity.NewJob("j1", entity.PriorityLow, data))
queue.Enqueue(ctx, entity.NewJob("j2", entity.PriorityHigh, data))
// j2 is dequeued first
```

---

## PII Detection and Masking

### Detecting PII

```go
m := morpheus.New()
ctx := context.Background()

detections, err := m.DetectPII(ctx, map[string]any{
    "email":       "john@example.com",
    "ssn":         "123-45-6789",
    "description": "Call me at 555-123-4567",
})

for _, d := range detections {
    fmt.Printf("Field: %s, Type: %s\n", d.Field, d.Type)
}
```

### Masking PII

```go
masked, err := m.MaskPII(ctx, map[string]any{
    "email": "john@example.com",
})
// masked["email"] is a masked version of the email
```

### Direct Usage

```go
import "github.com/abhipray-cpu/morpheus/pkg/adapter/privacy"

detector := privacy.NewPIIDetector()
masker := privacy.NewPIIMasker(detector)
tokenizer := privacy.NewTokenizer(encryptionKey) // 32-byte AES-256 key

// Detect
results, _ := detector.DetectPII(ctx, data)

// Mask (with field-name inference)
masked, _ := masker.MaskPII(ctx, data)

// Tokenize (AES-256, reversible)
tokenized, _ := tokenizer.Tokenize(ctx, data)
original, _ := tokenizer.Detokenize(ctx, tokenized)
```

### Audit Logging

```go
logger := privacy.NewAuditLogger(storageAdapter)
masker := privacy.NewPIIMaskerWithAudit(detector, logger)
// All masking operations are logged for compliance
```

---

## Format Conversion

Bidirectional conversion between JSON, YAML, and XML:

```go
m := morpheus.New()
ctx := context.Background()

// JSON → YAML
yaml, err := m.Convert(ctx, `{"name": "Alice", "age": 30}`, "json", "yaml")

// YAML → JSON
json, err := m.Convert(ctx, yamlString, "yaml", "json")

// JSON → XML
xml, err := m.Convert(ctx, jsonString, "json", "xml")
```

### Direct Usage

```go
import "github.com/abhipray-cpu/morpheus/pkg/domain/format"

converter := format.NewFormatConverter()
result, err := converter.Convert(ctx, input, format.JSON, format.YAML)
```

---

## Error Handling and Resilience

### Circuit Breaker

Prevents cascading failures with Closed/Open/Half-Open state machine:

```go
import errorpkg "github.com/abhipray-cpu/morpheus/pkg/adapter/error"

cb := errorpkg.NewCircuitBreaker(errorpkg.CircuitBreakerConfig{
    MaxFailures:  5,
    ResetTimeout: time.Minute,
})
```

### Retry with Exponential Backoff

```go
retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
    MaxAttempts:  3,
    InitialDelay: 100 * time.Millisecond,
    MaxDelay:     5 * time.Second,
    Multiplier:   2.0,
})
```

### Dead Letter Queue

Failed jobs are stored for later inspection and replay:

```go
dlq := errorpkg.NewDeadLetterQueue(storageAdapter)
```

### Error Coordinator

Composes circuit breaker + retry + DLQ into a single resilience layer:

```go
coordinator := errorpkg.NewCoordinator(errorpkg.CoordinatorConfig{
    EnableRetry:   true,
    EnableCircuit: true,
    EnableDLQ:     true,
}, retryHandler, circuitBreaker, dlq)

err := coordinator.Execute(ctx, job, operation)
```

---

## Observability

### In-Memory Metrics

```go
import "github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/memory"

metrics := memory.NewMemoryMetrics()
metrics.RecordCounter(ctx, "requests_total", 1, nil)
metrics.RecordHistogram(ctx, "request_duration", 0.5, nil)
metrics.RecordGauge(ctx, "active_connections", 10, nil)
```

### With Top-Level API

```go
m := morpheus.New(morpheus.WithMetrics(metricsAdapter))
// All transformations are automatically metered
```

---

## Production Best Practices

### Use Top-Level API with Options

```go
cache := memory.NewMemoryCache(10000, 10*time.Minute)
m := morpheus.New(
    morpheus.WithCache(cache),
    morpheus.WithCacheTTL(10*time.Minute),
)
defer m.Shutdown(context.Background())
```

### Context Propagation

Always pass context for cancellation and timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

result, err := m.Convert(ctx, jsonData, "json", "yaml")
```

### Graceful Shutdown

```go
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
<-sigChan

ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

m.Shutdown(ctx)
```

### Redis in Production

Use cluster or sentinel for high availability:

```go
cluster := redis.NewClusterClient(&redis.ClusterOptions{
    Addrs:        []string{"node1:6379", "node2:6379", "node3:6379"},
    PoolSize:     100,
    MinIdleConns: 10,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
})
cache := rediscache.NewRedisCacheFromClient(cluster, 1*time.Hour)
```

---

## Troubleshooting

### Transform Signature

`Transform()` takes `*entity.TransformContext`, **not** `context.Context`:

```go
// ✅ Correct
ctx := entity.NewTransformContext()
result, err := transformer.Transform(ctx, input)

// ❌ Wrong
result, err := transformer.Transform(context.Background(), input)
```

### Rule Engine Constructor

The rule engine requires a `CachePort`:

```go
// ✅ Correct
cache := memory.NewMemoryCache(1000, 5*time.Minute)
engine := rule.NewRuleEngine(cache, nil)

// ❌ No such function
engine := rule.NewEngineFromYAML("rules.yaml")
```

### Memory Cache Constructor

Takes `maxSize int` and `ttl time.Duration`:

```go
// ✅ Correct
cache := memory.NewMemoryCache(1000, 5*time.Minute)

// ❌ No Config struct
cache := memory.NewMemoryCache(memory.Config{MaxSize: 1000})
```

### Redis Cache Constructor

Use `NewRedisCacheFromClient` for non-standalone topologies:

```go
// Standalone shortcut
cache, err := rediscache.NewRedisCache("localhost:6379", 10*time.Minute)

// Any topology (cluster, sentinel, ring)
cache := rediscache.NewRedisCacheFromClient(universalClient, 10*time.Minute)
```

---

## Examples

See the `examples/` directory for complete working examples:

| # | Example | What It Demonstrates |
|---|---|---|
| 01 | [Config-Driven Cache](../examples/01_config_driven_cache/) | Memory, Redis, multi-level cache |
| 02 | [Config-Driven Queue](../examples/02_config_driven_queue/) | Priority queuing, worker pools |
| 03 | [Transformer Factory](../examples/03_transformer_factory/) | Built-in + custom transformers |
| 04 | [Rule Engine](../examples/04_rule_engine_yaml/) | YAML rules, condition evaluation |
| 05 | [DAG Pipeline](../examples/05_dag_pipeline/) | Parallel execution, dependency resolution |
| 06 | [PII Workflow](../examples/06_pii_workflow/) | Detection, masking, audit logging |
| 07 | [Production E-Commerce](../examples/07_production_ecommerce/) | End-to-end with resilience patterns |

```bash
make run-example E=01   # Run a specific example
make examples           # List all examples
```

---

## API Reference

See [GoDoc](https://pkg.go.dev/github.com/abhipray-cpu/morpheus) for complete API documentation.

---

**Last Updated**: February 2026
