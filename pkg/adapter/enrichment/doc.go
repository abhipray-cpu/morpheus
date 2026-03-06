// Package enrichment provides OPTIONAL infrastructure adapters for data
// enrichment — fetching supplementary data from external sources (APIs,
// databases, Redis) to augment transformation inputs.
//
// This package is NOT required for core data transformation functionality.
// It is provided as a convenience for pipelines that need to look up
// external data. Most teams already have their own API clients and
// database access layers — use this only if it fits your needs.
package enrichment
