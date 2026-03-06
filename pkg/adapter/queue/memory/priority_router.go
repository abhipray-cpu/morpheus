package memory

import "github.com/abhipray-cpu/morpheus/pkg/adapter/queue/shared"

// QueueConfig is a type alias for backward compatibility
type QueueConfig = shared.QueueConfig

// priorityRouter is a type alias for backward compatibility
type priorityRouter = shared.PriorityRouter

// NewPriorityRouter creates a new public priority router with given config (backward compatible export)
func NewPriorityRouter(config QueueConfig) *priorityRouter {
	return shared.NewPriorityRouter(config)
}
