package api

import (
	"context"

	"golang.org/x/time/rate"
)

// RateLimiter controls the rate of API requests
// Uses token bucket algorithm for smooth rate limiting
type RateLimiter struct {
	limiter *rate.Limiter
}

// NewRateLimiter creates a new rate limiter with given RPS
// burst is set equal to RPS for smooth bursts
func NewRateLimiter(rps float64) *RateLimiter {
	if rps <= 0 {
		rps = 100
	}
	return &RateLimiter{
		limiter: rate.NewLimiter(rate.Limit(rps), int(rps)),
	}
}

// Wait blocks until a token is available for the request
// Returns error if context is cancelled
func (rl *RateLimiter) Wait(ctx context.Context) error {
	return rl.limiter.Wait(ctx)
}

// Allow returns true if a token is immediately available
func (rl *RateLimiter) Allow() bool {
	return rl.limiter.Allow()
}
