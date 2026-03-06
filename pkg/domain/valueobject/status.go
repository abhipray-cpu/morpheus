package valueobject

// Status represents the lifecycle state of a job
type Status int

const (
	StatusPending    Status = iota // 0 - Job queued, waiting to be processed
	StatusProcessing               // 1 - Job is currently being processed
	StatusSuccess                  // 2 - Job completed successfully (final)
	StatusFailed                   // 3 - Job failed with error (final)
	StatusCancelled                // 4 - Job was cancelled by user (final)
)

// String returns the string representation of status
func (s Status) String() string {
	switch s {
	case StatusPending:
		return "PENDING"
	case StatusProcessing:
		return "PROCESSING"
	case StatusSuccess:
		return "SUCCESS"
	case StatusFailed:
		return "FAILED"
	case StatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// IsValid checks if status is a valid value
func (s Status) IsValid() bool {
	return s >= StatusPending && s <= StatusCancelled
}

// IsFinal checks if status represents a final state
func (s Status) IsFinal() bool {
	return s == StatusSuccess || s == StatusFailed || s == StatusCancelled
}

// IsTerminal is an alias for IsFinal
func (s Status) IsTerminal() bool {
	return s.IsFinal()
}

// CanTransitionTo checks if transition from current to target status is allowed
func (s Status) CanTransitionTo(target Status) bool {
	// Once in final state, no transitions allowed
	if s.IsFinal() {
		return false
	}

	// Valid transitions
	switch s {
	case StatusPending:
		// From pending: can go to processing or cancelled
		return target == StatusProcessing || target == StatusCancelled

	case StatusProcessing:
		// From processing: can go to success or failed
		return target == StatusSuccess || target == StatusFailed

	default:
		return false
	}
}
