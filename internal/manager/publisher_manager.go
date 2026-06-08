package manager

import (
	"errors"
	"fmt"
	"sync"

	"sol-go/internal/logging"
	"sol-go/internal/metrics"
	"sol-go/internal/publisher"
	"sol-go/internal/solace"
)

var ErrNotFound = errors.New("instance not found")

// PublisherView is the read model the UI consumes for one publisher.
type PublisherView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	State      string  `json:"state"`
	Mode       string  `json:"mode"`
	Topic      string  `json:"topic"`
	ConfigRate int     `json:"configRate"`
	Msgs       int64   `json:"msgs"`
	Bytes      int64   `json:"bytes"`
	Errors     int64   `json:"errors"`
	UptimeSec  float64 `json:"uptimeSec"`
}

type managedPublisher struct {
	pub      *publisher.Publisher
	counters *metrics.Counters
}

type PublisherManager struct {
	mu    sync.RWMutex
	items map[string]*managedPublisher
	order []string
	dial  solace.Dialer
	log   *logging.Logger
	seq   int
}

func NewPublisherManager(dial solace.Dialer, log *logging.Logger) *PublisherManager {
	return &PublisherManager{items: map[string]*managedPublisher{}, dial: dial, log: log}
}

func (m *PublisherManager) Add(conn solace.ConnectionConfig, cfg publisher.Config) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	id := fmt.Sprintf("pub-%d", m.seq)
	c := &metrics.Counters{}
	p := publisher.New(id, cfg, conn, m.dial, c, m.log)
	m.items[id] = &managedPublisher{pub: p, counters: c}
	m.order = append(m.order, id)
	m.log.Info("manager", "added publisher "+id)
	return id, nil
}

func (m *PublisherManager) get(id string) (*managedPublisher, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	mp, ok := m.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return mp, nil
}

func (m *PublisherManager) Start(id string) error {
	mp, err := m.get(id)
	if err != nil {
		return err
	}
	return mp.pub.Start()
}

func (m *PublisherManager) Stop(id string) error {
	mp, err := m.get(id)
	if err != nil {
		return err
	}
	mp.pub.Stop()
	return nil
}

func (m *PublisherManager) Remove(id string) error {
	mp, err := m.get(id)
	if err != nil {
		return err
	}
	mp.pub.Stop()
	m.mu.Lock()
	delete(m.items, id)
	for i, x := range m.order {
		if x == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	m.mu.Unlock()
	m.log.Info("manager", "removed publisher "+id)
	return nil
}

func (m *PublisherManager) Pause(id string) error {
	return m.cmd(id, func(p *publisher.Publisher) { p.Pause() })
}
func (m *PublisherManager) Resume(id string) error {
	return m.cmd(id, func(p *publisher.Publisher) { p.Resume() })
}
func (m *PublisherManager) SetRate(id string, rate int) error {
	return m.cmd(id, func(p *publisher.Publisher) { p.SetRate(rate) })
}

func (m *PublisherManager) cmd(id string, fn func(*publisher.Publisher)) error {
	mp, err := m.get(id)
	if err != nil {
		return err
	}
	fn(mp.pub)
	return nil
}

// Snapshots returns cumulative message totals per publisher id (for the rate tracker).
func (m *PublisherManager) Snapshots() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]int64, len(m.items))
	for id, mp := range m.items {
		out[id] = mp.counters.Snapshot().Msgs
	}
	return out
}

// Views returns the UI read model for all publishers in insertion order.
func (m *PublisherManager) Views() []PublisherView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	views := make([]PublisherView, 0, len(m.order))
	for _, id := range m.order {
		mp := m.items[id]
		s := mp.counters.Snapshot()
		cfg := mp.pub.Config()
		views = append(views, PublisherView{
			ID: id, Name: cfg.Name, State: string(mp.pub.State()), Mode: string(cfg.Mode),
			Topic: cfg.Topic, ConfigRate: cfg.RateMsgsPerSec,
			Msgs: s.Msgs, Bytes: s.Bytes, Errors: s.Errors, UptimeSec: s.Uptime.Seconds(),
		})
	}
	return views
}
