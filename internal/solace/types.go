package solace

// ConnectionConfig holds per-instance broker connection settings (Phase 1: plain text).
type ConnectionConfig struct {
	Host       string
	VPN        string
	Username   string
	Password   string
	ClientName string
}

// Message is a received message reduced to what the app needs.
type Message struct {
	Topic   string
	Payload []byte
}

// Session is one connected link to the broker.
type Session interface {
	NewPublisher() (Publisher, error)
	NewReceiver(topic string) (Receiver, error)
	Close() error
}

type Publisher interface {
	Publish(topic string, payload []byte) error
	Close() error
}

type Receiver interface {
	Messages() <-chan Message
	Close() error
}

// Dialer creates a connected Session. Real impl uses the SDK; tests use the fake.
type Dialer func(cfg ConnectionConfig) (Session, error)
