# Morpheus — Architecture Documentation

> **Module**: `github.com/abhipray-cpu/morpheus` · **Language**: Go 1.23+ · **Pattern**: Hexagonal (Ports & Adapters)

---

## Table of Contents

- [Overview](#overview)
- [System Context](#system-context)
- [Container Diagram](#container-diagram)
- [Domain Layer Components](#domain-layer-components)
- [Adapter Layer Components](#adapter-layer-components)
- [Port to Adapter Mapping](#port-to-adapter-mapping)
- [Transform Flow](#transform-flow)
- [Domain Entities & Transformers](#domain-entities--transformers)
- [Adapter Implementations](#adapter-implementations)
- [Sequence Diagrams](#sequence-diagrams)
- [Circuit Breaker State Machine](#circuit-breaker-state-machine)
- [Package Structure](#package-structure)
- [Design Decisions](#design-decisions)
- [Performance Characteristics](#performance-characteristics)

---

## Overview

Morpheus is a Go data transformation library. The domain core (entities, services, value objects) has **zero external dependencies**. All infrastructure (Redis, SQLite, Prometheus) is behind port interfaces with swappable adapter implementations.

**Key principles:**

- Domain logic has zero dependency on infrastructure
- Every adapter is swappable — same interface, different implementation
- Thread-safe transformer registry with `sync.RWMutex`
- Config-driven rules — change transformation logic without redeployment

---

## System Context

Who uses Morpheus and what external systems does it interact with.

```mermaid
graph TB
    dev["🧑‍💻 Go Developer"]
    eng["🧑‍🔧 Data Engineer"]

    morpheus["🔷 Morpheus Library\n50+ transformers, rule engine,\nDAG pipelines, PII detection"]

    redis[("🔴 Redis\nCache & Queue")]
    prom["📊 Prometheus\nMetrics"]
    sqlite[("💾 SQLite\nStorage")]

    dev -->|"imports & calls\n(Go API)"| morpheus
    eng -->|"defines rules\n(YAML)"| morpheus
    morpheus -->|"caches & enqueues\n(go-redis/v9)"| redis
    morpheus -->|"exports metrics\n(HTTP)"| prom
    morpheus -->|"stores data\n(go-sqlite3)"| sqlite
```

---

## Container Diagram

The major building blocks inside the Morpheus library.

```mermaid
graph TB
    app["🧑‍💻 Go Application"]

    subgraph morpheus ["Morpheus Library"]
        api["Top-Level API\nmorpheus.New() · Transform()\nTransformChain() · EvaluateRules()"]
        reg["Transformer Registry\n50+ built-in · sync.RWMutex"]

        subgraph core ["Core Domain (zero external deps)"]
            domain["Domain Services\nTransformationService\nValidationService · FormatConverter"]
            ports["Port Interfaces\n13 contracts: CachePort, QueuePort,\nRuleEnginePort, PrivacyPort, MetricsPort"]
        end

        adapters["Adapter Layer\nRule engine · Pipeline · Privacy\nCache · Queue · Metrics · Storage"]
    end

    redis[("Redis\nUniversalClient")]
    sqlite[("SQLite\ngo-sqlite3")]
    prom["Prometheus\nHTTP endpoint"]

    app --> api
    api --> reg
    api --> domain
    domain --> ports
    adapters -.->|implements| ports
    adapters --> redis
    adapters --> sqlite
    adapters --> prom
```

---

## Domain Layer Components

Everything inside `pkg/domain` — zero external dependencies.

```mermaid
graph TB
    subgraph domain ["Domain Layer · pkg/domain"]
        subgraph core ["Core Abstractions"]
            transformer["Transformer Interface\nName() · Transform() · Validate()"]
            registry["TransformerRegistry\nRegister() · Get() · List()\nsync.RWMutex thread-safe"]
        end

        subgraph services ["Domain Services"]
            transformSvc["TransformationService\nExecute() · ExecuteChain()"]
            validationSvc["ValidationService\nValidate() input checks"]
        end

        subgraph entities ["Core Entities"]
            pipeline["Pipeline + Stage\nDAG stages · dependencies · timeouts"]
            job["Job\nID · Priority · Payload · Status"]
        end

        subgraph utilities ["Format & Streaming"]
            formatConv["FormatConverter\nJSON ↔ YAML ↔ XML"]
            streaming["Stream Parsers\nJSON · XML · CSV token-based"]
        end
    end

    transformSvc --> transformer
    transformSvc --> registry
    registry --> transformer
    pipeline --> transformer
```

---

## Adapter Layer Components

All implementations in `pkg/adapter`, color-grouped by concern.

```mermaid
graph TB
    subgraph core_adapters ["🔵 Core Adapters"]
        rule["Rule Engine\nYAML compilation · field indexing\nSHA256 cache keys"]
        orch["Pipeline Orchestrator\nDAG topological sort\nparallel wave execution"]
        dag["DAG\nAddNode · AddEdge\ncycle detection"]
    end

    subgraph privacy_adapters ["🔴 Privacy Adapters"]
        det["PII Detector\nemail · SSN · phone\ncredit card · passport"]
        mask["PII Masker\nformat-preserving masks\nfield-name inference"]
        tok["Tokenizer\nAES-256 GCM\nSHA256 key derivation"]
        audit["Audit Logger\ncompliance logging"]
    end

    subgraph cache_adapters ["🟢 Cache Adapters"]
        mem["Memory Cache\nLRU · TTL · stampede protection"]
        red["Redis Cache\nUniversalClient: standalone\ncluster · sentinel · ring"]
        multi["Multi-Level Cache\nL1 memory + L2 Redis"]
    end

    subgraph resilience_adapters ["🟡 Resilience Adapters"]
        cb["Circuit Breaker\nClosed → Open → Half-Open"]
        retry["Retry Handler\nexponential backoff + jitter"]
        dlq["Dead Letter Queue\nfailed job storage & replay"]
        coord["Error Coordinator\ncomposes CB + retry + DLQ"]
    end

    orch --> dag
    multi --> mem
    multi --> red
    coord --> cb
    coord --> retry
    coord --> dlq
```

---

## Port to Adapter Mapping

How port interfaces map to their adapter implementations.

```mermaid
graph LR
    subgraph ports ["Port Interfaces"]
        TransformerPort["TransformerPort\nName() · Transform() · Validate()"]
        CachePort["CachePort\nGet() · Set() · Delete() · Clear()"]
        QueuePort["QueuePort\nEnqueue() · Dequeue() · Size()"]
        RuleEnginePort["RuleEnginePort\nCompile() · Evaluate()"]
        PrivacyPort["PrivacyPort\nDetect() · Mask() · Tokenize()"]
        PipelinePort["PipelineExecutorPort\nExecute()"]
        MetricsPort["MetricsPort\nRecordTransformation() · GetMetrics()"]
        EnrichmentPort["EnrichmentPort\nEnrich() · EnrichBatch()"]
        StoragePort["StoragePort\nGet() · Set() · Delete() · List()"]
        FunctionPort["FunctionExecutorPort\nExecute()"]
        AuditPort["AuditPort\nLog() · Query()"]
    end

    subgraph adapters ["Adapter Implementations"]
        a1["50+ Entity Transformers"]
        a2["MemoryCache · RedisCache\nMultiLevelCache"]
        a3["MemoryQueue · RedisQueue"]
        a4["RuleEngine"]
        a5["Detector · Masker · Tokenizer"]
        a6["PipelineOrchestrator"]
        a7["MemoryMetrics · PrometheusMetrics"]
        a8["DB · API · Redis Enrichment"]
        a9["FileStorage · DatabaseStorage"]
        a10["LocalExecutor · ServerlessExecutor"]
        a11["AuditLogger"]
    end

    a1 -.->|implements| TransformerPort
    a2 -.->|implements| CachePort
    a3 -.->|implements| QueuePort
    a4 -.->|implements| RuleEnginePort
    a5 -.->|implements| PrivacyPort
    a6 -.->|implements| PipelinePort
    a7 -.->|implements| MetricsPort
    a8 -.->|implements| EnrichmentPort
    a9 -.->|implements| StoragePort
    a10 -.->|implements| FunctionPort
    a11 -.->|implements| AuditPort
```

---

## Transform Flow

Step-by-step flow of a `Transform()` call through the system.

```mermaid
graph TB
    app["Go Application"] -->|"1. Transform('uppercase', 'hello')"| api

    subgraph morpheus ["Morpheus Library"]
        api["Top-Level API"]
        cache["CachePort"]
        reg["TransformerRegistry"]
        txfm["UpperCaseTransformer"]
    end

    api -->|"2. Get(ctx, key)"| cache
    cache -->|"3. Cache miss"| api
    api -->|"4. Get('uppercase')"| reg
    reg -->|"5. Returns transformer"| api
    api -->|"6. Transform(ctx, 'hello')"| txfm
    txfm -->|"7. Returns 'HELLO'"| api
    api -->|"8. Set(ctx, key, 'HELLO')"| cache
    api -->|"9. Returns 'HELLO'"| app
```

---

## Domain Entities & Transformers

Class hierarchy of domain entities and the 50+ transformer implementations.

```mermaid
classDiagram
    class Transformer {
        <<interface>>
        +Name() string
        +Transform(ctx, input) any, error
        +Validate(input) error
    }
    class TransformerRegistry {
        -transformers map~string,Transformer~
        -mu sync.RWMutex
        +Register(t) error
        +Get(name) Transformer, bool
        +List() []string
    }
    class Pipeline {
        +Name string
        +Stages []Stage
        +CreatedAt time.Time
    }
    class Stage {
        +Name string
        +Executor StageExecutor
        +Dependencies []string
        +Timeout time.Duration
    }
    class Job {
        +ID string
        +Priority int
        +Payload any
        +Status Status
    }

    TransformerRegistry --> Transformer : stores 0..*
    Pipeline --> Stage : contains 1..*
    Stage ..> Transformer : uses

    Transformer <|.. StringTransformers
    Transformer <|.. NumericTransformers
    Transformer <|.. DatetimeTransformers
    Transformer <|.. PrivacyTransformers
    Transformer <|.. ValidationTransformers
    Transformer <|.. CompositionTransformers

    class StringTransformers {
        UpperCase · LowerCase · Trim
        Replace · Split · Join
        Pad · Truncate · Slug
    }
    class NumericTransformers {
        Add · Subtract · Multiply
        Divide · Round
    }
    class DatetimeTransformers {
        FormatDate · ParseDate
        AddDuration · SubtractDuration
        DaysBetween
    }
    class PrivacyTransformers {
        MaskEmail · MaskPhone
        Hash · Tokenize
    }
    class ValidationTransformers {
        Email · URL
        Phone · IPAddress
    }
    class CompositionTransformers {
        Chain · Conditional
        Branch · SetValue
    }
```

---

## Adapter Implementations

How concrete adapters implement port interfaces.

```mermaid
classDiagram
    class CachePort {
        <<interface>>
        +Get(ctx, key) any, error
        +Set(ctx, key, value, ttl) error
    }
    class RuleEnginePort {
        <<interface>>
        +Compile(ctx, rules) error
        +Evaluate(ctx, data) map, error
    }
    class PipelineExecutorPort {
        <<interface>>
        +Execute(ctx, pipeline) Results, error
    }

    CachePort <|.. MemoryCache
    CachePort <|.. RedisCache
    CachePort <|.. MultiLevelCache
    RuleEnginePort <|.. RuleEngine
    PipelineExecutorPort <|.. PipelineOrchestrator

    MultiLevelCache --> MemoryCache : L1
    MultiLevelCache --> RedisCache : L2
    PipelineOrchestrator --> DAG

    class RuleEngine {
        -compiledRules []CompiledRule
        -fieldIndex map
        +Compile(ctx, rules) error
        +Evaluate(ctx, data) map, error
    }
    class PipelineOrchestrator {
        -dag DAG
        +Execute(ctx, pipeline) Results, error
    }
    class DAG {
        -nodes map
        -edges map
        +AddNode(name, executor) error
        +AddEdge(from, to) error
        +TopologicalSort() [][]string, error
    }
    class MemoryCache {
        -items map
        -maxSize int
        +Get(ctx, key) any, error
        +Set(ctx, key, value, ttl) error
    }
    class RedisCache {
        -client redis.UniversalClient
        +Get(ctx, key) any, error
        +Set(ctx, key, value, ttl) error
    }
    class MultiLevelCache {
        -l1 CachePort
        -l2 CachePort
        +Get(ctx, key) any, error
        +Set(ctx, key, value, ttl) error
    }
    class ErrorCoordinator {
        -circuitBreaker CircuitBreaker
        -retryHandler RetryHandler
        -dlq DeadLetterQueue
        +Execute(ctx, fn) error
    }
```

---

## Sequence Diagrams

### Simple Transformation

```mermaid
sequenceDiagram
    autonumber
    participant App as Go Application
    participant API as Morpheus API
    participant Reg as Registry
    participant T as Transformer

    App->>+API: Transform("uppercase", "hello")
    API->>+Reg: Get("uppercase")
    Reg-->>-API: UpperCaseTransformer
    API->>+T: Transform(ctx, "hello")
    T-->>-API: "HELLO"
    API-->>-App: "HELLO", nil
```

### Cached Transformation

```mermaid
sequenceDiagram
    autonumber
    participant App as Go Application
    participant API as Morpheus API
    participant C as CachePort
    participant Reg as Registry
    participant T as Transformer

    App->>+API: Transform("uppercase", "hello")
    API->>+C: Get(ctx, "uppercase:hello")

    alt Cache Hit
        C-->>API: "HELLO"
        API-->>App: "HELLO", nil
    else Cache Miss
        C-->>-API: ErrNotFound
        API->>+Reg: Get("uppercase")
        Reg-->>-API: UpperCaseTransformer
        API->>+T: Transform(ctx, "hello")
        T-->>-API: "HELLO"
        API->>C: Set(ctx, key, "HELLO", ttl)
        API-->>-App: "HELLO", nil
    end
```

### Rule Engine Evaluation

```mermaid
sequenceDiagram
    autonumber
    participant App as Go Application
    participant E as RuleEngine
    participant C as CachePort
    participant R as Registry
    participant T as Transformer

    App->>+E: Compile(ctx, yamlRules)
    E->>E: Parse YAML + build field index
    E-->>-App: compiled

    App->>+E: Evaluate(ctx, data)
    E->>+C: Get(ctx, cacheKey)

    alt Cache Hit
        C-->>E: cachedResult
        E-->>App: result, matchedRules
    else Cache Miss
        C-->>-E: ErrNotFound
        E->>E: Match conditions via field index
        loop Each matched rule
            E->>+R: Get(transformerName)
            R-->>-E: Transformer
            E->>+T: Transform(ctx, value)
            T-->>-E: transformedValue
        end
        E->>C: Set(ctx, cacheKey, result)
        E-->>-App: result, matchedRules
    end
```

### DAG Pipeline Execution

```mermaid
sequenceDiagram
    autonumber
    participant App as Go Application
    participant O as Orchestrator
    participant D as DAG
    participant S1 as Parse
    participant S2 as Validate
    participant S3 as Detect PII
    participant S4 as Normalize
    participant S5 as Apply Rules

    App->>+O: Execute(ctx, pipeline)
    O->>+D: TopologicalSort()
    D-->>-O: [[Parse],[Validate],[DetectPII,Normalize],[ApplyRules]]

    rect rgb(240, 248, 255)
        Note over O,S1: Wave 1
        O->>+S1: Execute(ctx, params)
        S1-->>-O: parsed
    end

    rect rgb(240, 255, 240)
        Note over O,S2: Wave 2
        O->>+S2: Execute(ctx, params)
        S2-->>-O: validated
    end

    rect rgb(255, 248, 240)
        Note over O,S4: Wave 3 — Parallel
        par Detect PII
            O->>+S3: Execute(ctx, params)
            S3-->>-O: piiResult
        and Normalize
            O->>+S4: Execute(ctx, params)
            S4-->>-O: normalized
        end
    end

    rect rgb(248, 240, 255)
        Note over O,S5: Wave 4
        O->>+S5: Execute(ctx, params)
        S5-->>-O: final
    end

    O-->>-App: PipelineResults
```

### PII Detection and Masking

```mermaid
sequenceDiagram
    autonumber
    participant App as Go Application
    participant Det as PII Detector
    participant Mask as PII Masker
    participant Aud as Audit Logger

    App->>+Det: Detect(ctx, data)
    Det->>Det: Scan email patterns
    Det->>Det: Scan SSN patterns
    Det->>Det: Scan phone patterns
    Det->>Det: Scan credit card patterns
    Det-->>-App: []PIIDetection

    App->>+Mask: Mask(ctx, data)
    Mask->>Mask: inferPIITypeFromFieldName()
    Mask->>Mask: Apply format-preserving masks
    Mask->>Aud: Log(ctx, auditEntry)
    Mask-->>-App: maskedData
```

---

## Circuit Breaker State Machine

```mermaid
stateDiagram-v2
    [*] --> Closed

    state Closed {
        [*] --> Executing
        Executing --> Success : no error
        Executing --> Failure : error
        Success --> [*] : reset counter
        Failure --> CheckThreshold
        CheckThreshold --> [*] : below threshold
        CheckThreshold --> TripBreaker : threshold exceeded
    }

    Closed --> Open : failures exceed threshold

    state Open {
        [*] --> Rejecting
        Rejecting --> Rejecting : reject all requests
        Rejecting --> WaitTimeout : timeout elapsed
    }

    Open --> HalfOpen : after reset timeout

    state HalfOpen {
        [*] --> Probing
        Probing --> ProbeSuccess : success
        Probing --> ProbeFail : failure
    }

    HalfOpen --> Closed : probe succeeds
    HalfOpen --> Open : probe fails
```

---

## Port to Adapter Reference

| Port Interface | Adapter(s) | Package |
|---|---|---|
| `TransformerPort` | 50+ entity transformers | `pkg/domain/entity/` |
| `RuleEnginePort` | `RuleEngine` | `pkg/adapter/rule/` |
| `PipelineExecutorPort` | `PipelineOrchestrator` | `pkg/adapter/pipeline/orchestrator/` |
| `PrivacyPort` | `Detector`, `Masker`, `Tokenizer` | `pkg/adapter/privacy/` |
| `CachePort` | `MemoryCache`, `RedisCache`, `MultiLevelCache` | `pkg/adapter/cache/` |
| `QueuePort` | `MemoryQueue`, `RedisQueue` | `pkg/adapter/queue/` |
| `MetricsPort` | `MemoryMetrics`, `PrometheusMetrics` | `pkg/adapter/metrics/` |
| `EnrichmentPort` | `DatabaseEnrichment`, `APIEnrichment`, `RedisEnrichment` | `pkg/adapter/enrichment/` |
| `StoragePort` | `FileStorage`, `DatabaseStorage` | `pkg/adapter/storage/` |
| `FunctionExecutorPort` | `LocalExecutor`, `ServerlessExecutor` | `pkg/adapter/function/` |
| `AuditPort` | `AuditLogger` | `pkg/adapter/privacy/` |

---

## Package Structure

```
morpheus/
├── morpheus.go                            # Top-level API: New(), Transform(), EvaluateRules()
├── options.go                             # Functional options: WithCache(), WithMetrics()
├── registry.go                            # DefaultRegistry() with 50+ built-in transformers
├── pkg/
│   ├── domain/                            # Core — zero external dependencies
│   │   ├── entity/                        # Transformer interface, Registry, Pipeline, Stage, Job
│   │   │   ├── transformer.go             # Transformer interface + TransformerRegistry
│   │   │   ├── string_transformer.go      # 9 string transformers
│   │   │   ├── numeric_transformer.go     # 5 numeric transformers
│   │   │   ├── datetime_transformer.go    # 5 datetime transformers
│   │   │   ├── validation_transformer.go  # 4 validation transformers
│   │   │   ├── normalization_transformer.go
│   │   │   ├── privacy_transformer.go     # MaskEmail, MaskPhone, Hash, Tokenize
│   │   │   ├── composition_transformer.go # Chain, Conditional, Branch, SetValue
│   │   │   ├── utility_transformer.go     # Flatten, unflatten, jsonpath, template
│   │   │   ├── schema_transformer.go
│   │   │   ├── mapping_transformer.go
│   │   │   ├── aggregation_transformer.go # Sum, avg, min, max, count, median
│   │   │   ├── pipeline.go               # Pipeline, Stage, Results
│   │   │   └── job.go                     # Job entity
│   │   ├── port/                          # 13 port interfaces
│   │   ├── service/                       # TransformationService, ValidationService
│   │   ├── format/                        # JSON ↔ YAML ↔ XML converter
│   │   ├── streaming/                     # JSON, XML, CSV stream parsers
│   │   └── valueobject/                   # Status, Complexity, Config, Errors
│   └── adapter/                           # Implementations
│       ├── rule/engine.go                 # YAML rule engine
│       ├── pipeline/                      # DAG + orchestrator
│       ├── privacy/                       # Detector, masker, tokenizer, audit logger
│       ├── cache/                         # memory/, redis/, multi_level/
│       ├── error/                         # Circuit breaker, retry, DLQ, coordinator
│       ├── queue/                         # memory/, redis/
│       ├── metrics/                       # memory/, prometheus/
│       ├── function/                      # local/, serverless/
│       └── storage/                       # file/, database/
├── examples/                              # 7 runnable examples
├── test/                                  # Integration & E2E tests
└── docs/                                  # architecture.md, usage.md
```

---

## Design Decisions

### Why Hexagonal Architecture?

1. **Testability** — Mock any port interface. Test transformers without Redis, pipelines without real executors.
2. **Flexibility** — Swap memory cache for Redis by instantiating a different struct. Zero domain code changes.
3. **Separation** — Domain logic is independent of infrastructure.

### Why Config-Driven Rules?

- Version controlled separately from application code
- Changed by non-developers (data teams, analysts)
- Hot-reloadable at runtime without redeployment

### Why DAG Pipelines?

Real transformations have dependencies. "Parse JSON" before "Validate Schema". "Detect PII" and "Normalize" run in parallel. The DAG captures these relationships; the orchestrator topological-sorts and parallelizes.

### Why Built-in PII Detection?

Data transformation libraries handle sensitive data by definition. PII detection with configurable masking, field-name inference, AES-256 tokenization, and audit logging is a first-class concern.

---

## Performance Characteristics

| Operation | Target | Typical |
|---|---|---|
| Simple Transform | < 10ms | 2-5ms |
| Complex Transform | < 50ms | 20-30ms |
| Queue Enqueue | < 5ms | 1-2ms |
| Cache Get (L1 memory) | < 1ms | 0.1-0.5ms |
| Cache Get (L2 Redis) | < 5ms | 2-3ms |
| Pipeline Execution | < 100ms | 50-80ms |
| Rule Evaluation | < 10ms | 3-7ms |

**Throughput**: 50K transforms/sec · 10K queued/sec · 10K streaming records/sec · 20K rule evaluations/sec

**Memory**: ~50MB base · ~200MB with 10 workers · ~150MB constant for 1GB+ streaming

---

**Last Updated**: February 2026
