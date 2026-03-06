// pkg/adapter/error/backoff.go
package error

import (
	"math"
	"math/rand"
	"time"
)

// BackoffConfig holds backoff configuration
type BackoffConfig struct {
	// InitialDelay is the initial backoff duration
	InitialDelay time.Duration
	// MaxDelay is the maximum backoff duration (cap)
	MaxDelay time.Duration
	// Multiplier is the backoff multiplier for exponential backoff
	Multiplier float64
	// JitterEnabled adds randomness to backoff
	JitterEnabled bool
}

// Backoff calculates backoff durations with exponential strategy
type Backoff struct {
	config BackoffConfig
	rng    *rand.Rand
}

// NewBackoff creates a new backoff calculator
func NewBackoff(config BackoffConfig) *Backoff {
	if config.InitialDelay <= 0 {
		config.InitialDelay = 100 * time.Millisecond
	}
	if config.MaxDelay <= 0 {
		config.MaxDelay = 30 * time.Second
	}
	if config.Multiplier <= 1.0 {
		config.Multiplier = 2.0
	}

	return &Backoff{
		config: config,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Next calculates the next backoff duration for the given attempt number
func (b *Backoff) Next(attempt int) time.Duration {
	// Calculate exponential backoff
	backoff := float64(b.config.InitialDelay) * math.Pow(b.config.Multiplier, float64(attempt))

	// Cap at max delay
	if backoff > float64(b.config.MaxDelay) {
		backoff = float64(b.config.MaxDelay)
	}

	delay := time.Duration(backoff)

	// Add jitter if enabled (random value between 0.5x and 1.5x)
	if b.config.JitterEnabled {
		jitter := b.rng.Float64() + 0.5 // Random value between 0.5 and 1.5
		delay = time.Duration(float64(delay) * jitter)

		// Ensure we don't exceed max delay after jitter
		if delay > b.config.MaxDelay {
			delay = b.config.MaxDelay
		}
	}

	return delay
}

// Reset resets the backoff state (if needed for stateful implementations)
func (b *Backoff) Reset() {
	// For stateless backoff, this is a no-op
	// Included for interface compatibility if needed in the future
}

// NextSequence returns a sequence of backoff durations for visualization/testing
func (b *Backoff) NextSequence(numAttempts int) []time.Duration {
	durations := make([]time.Duration, numAttempts)
	for i := 0; i < numAttempts; i++ {
		durations[i] = b.Next(i)
	}
	return durations
}
