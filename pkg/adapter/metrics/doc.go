// Package metrics provides OPTIONAL infrastructure adapters for recording
// transformation metrics (in-memory, Prometheus, or async).
//
// This package is NOT required for core data transformation functionality.
// It is provided as a convenience for observability. Most teams already
// have their own metrics stack (OpenTelemetry, DataDog, etc.) — use this
// only if it fits your needs.
package metrics
