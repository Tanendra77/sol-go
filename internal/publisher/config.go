package publisher

type PayloadMode string

const (
	PayloadFixed  PayloadMode = "fixed"
	PayloadRandom PayloadMode = "random"
)

type State string

const (
	StateStopped State = "stopped"
	StateRunning State = "running"
	StatePaused  State = "paused"
	StateError   State = "error"
)

// Config describes one publisher instance.
type Config struct {
	Name           string
	Topic          string
	Mode           PayloadMode
	RateMsgsPerSec int
	FixedPayload   string // PayloadFixed
	MinSize        int    // PayloadRandom
	MaxSize        int    // PayloadRandom
}
