# Changelog

All notable changes to Morpheus will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-02-08

### Added

#### Core
- 50+ built-in transformers across 8 categories (string, numeric, datetime, validation, normalization, privacy, composition, utility)
- `Transformer` interface with `Name()`, `Version()`, `Description()`, `Category()`, `Transform()`, `Validate()`
- `TransformerRegistry` for registering and looking up transformers by name or category
- `Pipeline` and `Stage` entities with DAG validation
- `TransformContext` for passing state between transformers
- `TransformResult` with success/error/metrics tracking

#### Rule Engine
- YAML-based rule compilation and evaluation
- Field indexing for fast condition matching
- Operators: `equals`, `not_equals`, `greater_than`, `less_than`, `in`, `not_in`, `contains`, `starts_with`, `ends_with`, `matches`
- AND/OR condition groups
- Priority-based rule ordering

#### Pipeline Orchestration
- DAG-based execution with topological sorting
- Parallel execution of independent stages
- Per-stage timeout and retry configuration
- Error propagation with dependent stage skipping

#### PII Detection & Masking
- Regex-based PII detection (email, SSN, phone, credit card, passport)
- Configurable masking strategies (partial, full, hash)
- AES-256 tokenization with reversible detokenization
- Audit logging for compliance tracking

#### Caching
- In-memory LRU cache with TTL
- Redis cache adapter
- Multi-level cache (L1 memory + L2 Redis) with stampede protection and cache warming

#### Resilience
- Circuit breaker (closed/open/half-open states)
- Retry handler with exponential backoff and jitter
- Dead letter queue for failed jobs
- Error coordinator composing retry + circuit breaker + DLQ

#### Format Conversion
- JSON ↔ YAML ↔ XML bidirectional conversion
- Format auto-detection from content

#### Stream Parsing
- Token-based JSON stream parser
- Token-based XML stream parser
- Token-based CSV stream parser

#### Queue System
- In-memory priority queue with worker pools
- Redis-backed queue
- Backpressure handling

#### Metrics
- In-memory metrics collector
- Prometheus adapter
- Async non-blocking metrics

#### Storage
- File-based key-value storage with atomic writes
- SQLite-backed storage

#### Infrastructure
- Hexagonal architecture (ports & adapters)
- 13 port interfaces
- 1300+ tests across unit, integration, and e2e
- 7 runnable examples
- GitHub Actions CI/CD
- MIT License
