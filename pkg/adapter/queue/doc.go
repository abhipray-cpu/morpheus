// Package queue provides OPTIONAL infrastructure adapters for job queuing
// (in-memory or Redis-backed) with priority routing and backpressure.
//
// This package is NOT required for core data transformation functionality.
// It is provided as a convenience for applications that need to queue
// transformation jobs. Most teams already have their own queue/task
// systems — use this only if it fits your needs.
package queue
