package consumer

type State string

const (
	StateStopped State = "stopped"
	StateRunning State = "running"
	StatePaused  State = "paused"
	StateError   State = "error"
)

// Config describes one consumer instance (Phase 1: direct topic subscription, view-only).
type Config struct {
	Name  string
	Topic string // subscription filter
}
