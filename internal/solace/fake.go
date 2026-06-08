package solace

import (
	"errors"
	"strings"
	"sync"
)

// FakeBroker is an in-memory broker for tests: exact-topic and "topic/>" wildcard match.
type FakeBroker struct {
	mu        sync.Mutex
	receivers []*fakeReceiver
	FailDial  bool
}

func NewFakeBroker() *FakeBroker { return &FakeBroker{} }

func (b *FakeBroker) Dialer() Dialer {
	return func(cfg ConnectionConfig) (Session, error) {
		if b.FailDial {
			return nil, errors.New("fake dial failed")
		}
		return &fakeSession{broker: b}, nil
	}
}

func (b *FakeBroker) deliver(topic string, payload []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, r := range b.receivers {
		if topicMatches(r.filter, topic) {
			select {
			case r.ch <- Message{Topic: topic, Payload: payload}:
			default:
			}
		}
	}
}

func (b *FakeBroker) addReceiver(r *fakeReceiver) {
	b.mu.Lock()
	b.receivers = append(b.receivers, r)
	b.mu.Unlock()
}

// topicMatches supports exact match and a trailing ">" multi-level wildcard.
func topicMatches(filter, topic string) bool {
	if filter == topic {
		return true
	}
	if strings.HasSuffix(filter, ">") {
		return strings.HasPrefix(topic, strings.TrimSuffix(filter, ">"))
	}
	return false
}

type fakeSession struct{ broker *FakeBroker }

func (s *fakeSession) NewPublisher() (Publisher, error) { return &fakePublisher{broker: s.broker}, nil }
func (s *fakeSession) NewReceiver(topic string) (Receiver, error) {
	r := &fakeReceiver{filter: topic, ch: make(chan Message, 1024)}
	s.broker.addReceiver(r)
	return r, nil
}
func (s *fakeSession) Close() error { return nil }

type fakePublisher struct{ broker *FakeBroker }

func (p *fakePublisher) Publish(topic string, payload []byte) error {
	p.broker.deliver(topic, payload)
	return nil
}
func (p *fakePublisher) Close() error { return nil }

type fakeReceiver struct {
	filter string
	ch     chan Message
}

func (r *fakeReceiver) Messages() <-chan Message { return r.ch }
func (r *fakeReceiver) Close() error             { return nil }
