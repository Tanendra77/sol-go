package manager

import (
	"fmt"
	"sync"

	"sol-go/internal/consumer"
	"sol-go/internal/logging"
	"sol-go/internal/metrics"
	"sol-go/internal/solace"
)

type ConsumerView struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	State     string  `json:"state"`
	Mode      string  `json:"mode"`
	Topic     string  `json:"topic"`
	Msgs      int64   `json:"msgs"`
	Bytes     int64   `json:"bytes"`
	Errors    int64   `json:"errors"`
	UptimeSec float64 `json:"uptimeSec"`
}

type managedConsumer struct {
	con      *consumer.Consumer
	counters *metrics.Counters
}

type ConsumerManager struct {
	mu    sync.RWMutex
	items map[string]*managedConsumer
	order []string
	dial  solace.Dialer
	log   *logging.Logger
	seq   int
}

func NewConsumerManager(dial solace.Dialer, log *logging.Logger) *ConsumerManager {
	return &ConsumerManager{items: map[string]*managedConsumer{}, dial: dial, log: log}
}

func (m *ConsumerManager) Add(conn solace.ConnectionConfig, cfg consumer.Config) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	id := fmt.Sprintf("con-%d", m.seq)
	c := &metrics.Counters{}
	con := consumer.New(id, cfg, conn, m.dial, c, m.log)
	m.items[id] = &managedConsumer{con: con, counters: c}
	m.order = append(m.order, id)
	m.log.Info("manager", "added consumer "+id)
	return id, nil
}

func (m *ConsumerManager) get(id string) (*managedConsumer, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	mc, ok := m.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return mc, nil
}

func (m *ConsumerManager) Start(id string) error {
	mc, err := m.get(id)
	if err != nil {
		return err
	}
	return mc.con.Start()
}

func (m *ConsumerManager) Stop(id string) error {
	mc, err := m.get(id)
	if err != nil {
		return err
	}
	mc.con.Stop()
	return nil
}

func (m *ConsumerManager) Remove(id string) error {
	mc, err := m.get(id)
	if err != nil {
		return err
	}
	mc.con.Stop()
	m.mu.Lock()
	delete(m.items, id)
	for i, x := range m.order {
		if x == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	m.mu.Unlock()
	m.log.Info("manager", "removed consumer "+id)
	return nil
}

func (m *ConsumerManager) Pause(id string) error {
	return m.cmd(id, func(c *consumer.Consumer) { c.Pause() })
}
func (m *ConsumerManager) Resume(id string) error {
	return m.cmd(id, func(c *consumer.Consumer) { c.Resume() })
}

func (m *ConsumerManager) cmd(id string, fn func(*consumer.Consumer)) error {
	mc, err := m.get(id)
	if err != nil {
		return err
	}
	fn(mc.con)
	return nil
}

func (m *ConsumerManager) Snapshots() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]int64, len(m.items))
	for id, mc := range m.items {
		out[id] = mc.counters.Snapshot().Msgs
	}
	return out
}

func (m *ConsumerManager) Views() []ConsumerView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	views := make([]ConsumerView, 0, len(m.order))
	for _, id := range m.order {
		mc := m.items[id]
		s := mc.counters.Snapshot()
		cfg := mc.con.Config()
		views = append(views, ConsumerView{
			ID: id, Name: cfg.Name, State: string(mc.con.State()), Mode: "direct",
			Topic: cfg.Topic, Msgs: s.Msgs, Bytes: s.Bytes, Errors: s.Errors, UptimeSec: s.Uptime.Seconds(),
		})
	}
	return views
}
