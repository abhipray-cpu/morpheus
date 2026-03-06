package entity

// Priority represents job priority levels
type Priority int

const (
	PriorityHigh   Priority = iota // 0 - Highest priority, 50% workers
	PriorityMedium                 // 1 - Medium priority, 30% workers
	PriorityLow                    // 2 - Lowest priority, 20% workers
)

// String returns the string representation of priority
func (p Priority) String() string {
	switch p {
	case PriorityHigh:
		return "HIGH"
	case PriorityMedium:
		return "MEDIUM"
	case PriorityLow:
		return "LOW"
	default:
		return "UNKNOWN"
	}
}

// IsValid checks if priority is a valid value
func (p Priority) IsValid() bool {
	return p >= PriorityHigh && p <= PriorityLow
}
