package consumer

import (
	"context"
	"errors"
	"sync"

	"sol-go/internal/logging"
	"sol-go/internal/metrics"
	"sol-go/internal/solace"
)

type cmdKind int

const (
	cmdPause cmdKind = iota
	cmdResume
)

type command struct {
	kind cmdKind
	ack  chan struct{} // closed by run() once applied; nil means fire-and-forget
}

type Consumer struct {
	id      string
	cfg     Config
	conn    solace.ConnectionConfig
	dial    solace.Dialer
	metrics *metrics.Counters
	log     *logging.Logger

	cmds chan command

	mu     sync.RWMutex
	state  State
	cancel context.CancelFunc
	done   chan struct{}
}

func New(id string, cfg Config, conn solace.ConnectionConfig, dial solace.Dialer, m *metrics.Counters, log *logging.Logger) *Consumer {
	return &Consumer{
		id: id, cfg: cfg, conn: conn, dial: dial, metrics: m, log: log,
		cmds: make(chan command, 8), state: StateStopped,
	}
}

func (c *Consumer) ID() string     { return c.id }
func (c *Consumer) Config() Config { return c.cfg }

func (c *Consumer) State() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

func (c *Consumer) setState(s State) {
	c.mu.Lock()
	c.state = s
	c.mu.Unlock()
}

func (c *Consumer) Snapshot() metrics.Snapshot { return c.metrics.Snapshot() }

func (c *Consumer) Start() error {
	c.mu.Lock()
	if c.state != StateStopped && c.state != StateError {
		c.mu.Unlock()
		return errors.New("consumer already started")
	}
	c.state = StateRunning
	c.mu.Unlock()

	session, err := c.dial(c.conn)
	if err != nil {
		c.setState(StateError)
		c.log.Error(c.id, "connect failed: "+err.Error())
		return err
	}
	recv, err := session.NewReceiver(c.cfg.Topic)
	if err != nil {
		_ = session.Close()
		c.setState(StateError)
		c.log.Error(c.id, "receiver create failed: "+err.Error())
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.mu.Lock()
	c.cancel = cancel
	c.done = done
	c.mu.Unlock()
	c.metrics.MarkStarted()
	c.log.Info(c.id, "subscribed "+c.cfg.Topic)
	go c.run(ctx, done, session, recv)
	return nil
}

func (c *Consumer) run(ctx context.Context, done chan struct{}, session solace.Session, recv solace.Receiver) {
	defer close(done)
	defer session.Close()
	defer recv.Close()
	defer func() {
		if r := recover(); r != nil {
			c.setState(StateError)
			c.log.Error(c.id, "worker panic recovered")
		}
	}()

	msgs := recv.Messages()
	paused := false
	for {
		select {
		case <-ctx.Done():
			return
		case cmd := <-c.cmds:
			switch cmd.kind {
			case cmdPause:
				paused = true
				c.log.Info(c.id, "paused")
			case cmdResume:
				paused = false
				c.log.Info(c.id, "resumed")
			}
			if cmd.ack != nil {
				close(cmd.ack)
			}
		case m, ok := <-msgs:
			if !ok {
				return
			}
			if paused {
				continue // drain but don't count while paused
			}
			c.metrics.RecordMessage(len(m.Payload))
		}
	}
}

func (c *Consumer) Stop() {
	c.mu.Lock()
	cancel, done := c.cancel, c.done
	c.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	<-done
	c.metrics.MarkStopped()
	c.mu.Lock()
	c.cancel = nil
	c.done = nil
	c.state = StateStopped
	c.mu.Unlock()
	c.log.Info(c.id, "stopped")
}

func (c *Consumer) Pause() {
	if !c.transitionFromActive(StatePaused) {
		return
	}
	c.sendSync(cmdPause)
}

func (c *Consumer) Resume() {
	if !c.transitionFromActive(StateRunning) {
		return
	}
	c.sendSync(cmdResume)
}

// transitionFromActive atomically moves to `to` only if currently running or paused.
func (c *Consumer) transitionFromActive(to State) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != StateRunning && c.state != StatePaused {
		return false
	}
	c.state = to
	return true
}

// sendSync delivers a command and waits until run() applies it, watching done so
// it can never hang if the worker exits (e.g. a concurrent Stop) first.
func (c *Consumer) sendSync(kind cmdKind) {
	c.mu.RLock()
	done := c.done
	c.mu.RUnlock()
	if done == nil {
		return
	}
	ack := make(chan struct{})
	select {
	case c.cmds <- command{kind: kind, ack: ack}:
	case <-done:
		return
	}
	select {
	case <-ack:
	case <-done:
	}
}
