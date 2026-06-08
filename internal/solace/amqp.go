package solace

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/Azure/go-amqp"
)

const opTimeout = 10 * time.Second

// Dial connects to a Solace broker over AMQP 1.0 with SASL PLAIN auth.
// Host may be "host:5672", "amqp://host:5672", or "amqps://host:5671";
// a bare host is prefixed with amqp://.
func Dial(cfg ConnectionConfig) (Session, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	opts := &amqp.ConnOptions{}
	if cfg.Username != "" || cfg.Password != "" {
		opts.SASLType = amqp.SASLTypePlain(cfg.Username, cfg.Password)
	}
	if cfg.ClientName != "" {
		opts.ContainerID = cfg.ClientName
	}
	conn, err := amqp.Dial(ctx, normalizeAddr(cfg.Host), opts)
	if err != nil {
		return nil, err
	}
	sess, err := conn.NewSession(ctx, nil)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &amqpSession{conn: conn, sess: sess}, nil
}

func normalizeAddr(host string) string {
	if strings.Contains(host, "://") {
		return host
	}
	return "amqp://" + host
}

type amqpSession struct {
	conn *amqp.Conn
	sess *amqp.Session
}

func (s *amqpSession) NewPublisher() (Publisher, error) {
	return &amqpPublisher{sess: s.sess, senders: map[string]*amqp.Sender{}}, nil
}

func (s *amqpSession) NewReceiver(topic string) (Receiver, error) {
	ctx, cancel := context.WithCancel(context.Background())
	r, err := s.sess.NewReceiver(ctx, topic, nil)
	if err != nil {
		cancel()
		return nil, err
	}
	rec := &amqpReceiver{recv: r, ch: make(chan Message, 1024), cancel: cancel, done: make(chan struct{})}
	go rec.loop(ctx)
	return rec, nil
}

func (s *amqpSession) Close() error { return s.conn.Close() }

// amqpPublisher lazily creates one AMQP sender per topic (Phase 1 uses a single topic).
type amqpPublisher struct {
	sess    *amqp.Session
	mu      sync.Mutex
	senders map[string]*amqp.Sender
}

func (p *amqpPublisher) sender(topic string) (*amqp.Sender, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s, ok := p.senders[topic]; ok {
		return s, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	s, err := p.sess.NewSender(ctx, topic, nil)
	if err != nil {
		return nil, err
	}
	p.senders[topic] = s
	return s, nil
}

func (p *amqpPublisher) Publish(topic string, payload []byte) error {
	s, err := p.sender(topic)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	return s.Send(ctx, amqp.NewMessage(payload), nil)
}

func (p *amqpPublisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.senders {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		_ = s.Close(ctx)
		cancel()
	}
	return nil
}

type amqpReceiver struct {
	recv   *amqp.Receiver
	ch     chan Message
	cancel context.CancelFunc
	done   chan struct{}
}

func (r *amqpReceiver) loop(ctx context.Context) {
	defer close(r.done)
	for {
		msg, err := r.recv.Receive(ctx, nil)
		if err != nil {
			return // ctx cancelled or link closed
		}
		_ = r.recv.AcceptMessage(ctx, msg)
		topic := ""
		if msg.Properties != nil && msg.Properties.To != nil {
			topic = *msg.Properties.To
		}
		select {
		case r.ch <- Message{Topic: topic, Payload: msg.GetData()}:
		default: // drop under backpressure; never block the receive loop
		}
	}
}

func (r *amqpReceiver) Messages() <-chan Message { return r.ch }

func (r *amqpReceiver) Close() error {
	r.cancel()
	<-r.done
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	return r.recv.Close(ctx)
}
