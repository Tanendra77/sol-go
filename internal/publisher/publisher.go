package publisher

import (
	"context"
	"errors"
	"sync"
	"time"

	"sol-go/internal/logging"
	"sol-go/internal/metrics"
	"sol-go/internal/solace"
)

type cmdKind int

const (
	cmdPause cmdKind = iota
	cmdResume
	cmdSetRate
)

type command struct {
	kind cmdKind
	rate int
	ack  chan struct{} // closed by run() once applied; nil means fire-and-forget
}

type Publisher struct {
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

func New(id string, cfg Config, conn solace.ConnectionConfig, dial solace.Dialer, m *metrics.Counters, log *logging.Logger) *Publisher {
	return &Publisher{
		id: id, cfg: cfg, conn: conn, dial: dial, metrics: m, log: log,
		cmds: make(chan command, 8), state: StateStopped,
	}
}

func (p *Publisher) ID() string { return p.id }

func (p *Publisher) Config() Config {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.cfg
}

func (p *Publisher) State() State {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.state
}

func (p *Publisher) setState(s State) {
	p.mu.Lock()
	p.state = s
	p.mu.Unlock()
}

func (p *Publisher) Snapshot() metrics.Snapshot { return p.metrics.Snapshot() }

func (p *Publisher) Start() error {
	// Reserve under the lock so a concurrent/double Start can't launch a second
	// worker and orphan the first.
	p.mu.Lock()
	if p.state != StateStopped && p.state != StateError {
		p.mu.Unlock()
		return errors.New("publisher already started")
	}
	p.state = StateRunning
	p.mu.Unlock()

	gen, err := newGenerator(p.cfg)
	if err != nil {
		p.setState(StateError)
		return err
	}
	session, err := p.dial(p.conn)
	if err != nil {
		p.setState(StateError)
		p.log.Error(p.id, "connect failed: "+err.Error())
		return err
	}
	pub, err := session.NewPublisher()
	if err != nil {
		_ = session.Close()
		p.setState(StateError)
		p.log.Error(p.id, "publisher create failed: "+err.Error())
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	p.mu.Lock()
	p.cancel = cancel
	p.done = done
	p.mu.Unlock()
	p.metrics.MarkStarted()
	p.log.Info(p.id, "started")
	go p.run(ctx, done, session, pub, gen)
	return nil
}

func (p *Publisher) run(ctx context.Context, done chan struct{}, session solace.Session, pub solace.Publisher, gen generator) {
	defer close(done)
	defer session.Close()
	defer pub.Close()
	defer func() {
		if r := recover(); r != nil {
			p.setState(StateError)
			p.log.Error(p.id, "worker panic recovered")
		}
	}()

	ticker := time.NewTicker(rateToInterval(p.cfg.RateMsgsPerSec))
	defer ticker.Stop()
	paused := false

	for {
		select {
		case <-ctx.Done():
			return
		case c := <-p.cmds:
			// State() is set synchronously by Pause/Resume so the UI reflects it
			// immediately; the loop applies the publish gate here, then acks.
			switch c.kind {
			case cmdPause:
				paused = true
				p.log.Info(p.id, "paused")
			case cmdResume:
				paused = false
				p.log.Info(p.id, "resumed")
			case cmdSetRate:
				ticker.Reset(rateToInterval(c.rate))
				p.mu.Lock()
				p.cfg.RateMsgsPerSec = c.rate
				p.mu.Unlock()
			}
			if c.ack != nil {
				close(c.ack)
			}
		case <-ticker.C:
			if paused {
				continue
			}
			payload := gen.Generate()
			if err := pub.Publish(p.cfg.Topic, payload); err != nil {
				p.metrics.RecordError()
				p.log.Error(p.id, "publish failed: "+err.Error())
				continue
			}
			p.metrics.RecordMessage(len(payload))
		}
	}
}

func (p *Publisher) Stop() {
	p.mu.Lock()
	cancel, done := p.cancel, p.done
	p.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	<-done
	p.metrics.MarkStopped()
	p.mu.Lock()
	p.cancel = nil
	p.done = nil
	p.state = StateStopped
	p.mu.Unlock()
	p.log.Info(p.id, "stopped")
}

func (p *Publisher) Pause() {
	if !p.transitionFromActive(StatePaused) {
		return
	}
	p.sendSync(cmdPause)
}

func (p *Publisher) Resume() {
	if !p.transitionFromActive(StateRunning) {
		return
	}
	p.sendSync(cmdResume)
}

// transitionFromActive atomically moves to `to` only if the publisher is
// currently running or paused, so a concurrent Stop can't leave a stale state.
func (p *Publisher) transitionFromActive(to State) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state != StateRunning && p.state != StatePaused {
		return false
	}
	p.state = to
	return true
}

func (p *Publisher) SetRate(msgsPerSec int) {
	p.send(command{kind: cmdSetRate, rate: msgsPerSec})
}

// sendSync delivers a command and waits until the run goroutine applies it.
// It also watches the worker's done channel so it can never hang if the worker
// exits (e.g. a concurrent Stop) before processing the command.
func (p *Publisher) sendSync(kind cmdKind) {
	p.mu.RLock()
	done := p.done
	p.mu.RUnlock()
	if done == nil {
		return
	}
	ack := make(chan struct{})
	select {
	case p.cmds <- command{kind: kind, ack: ack}:
	case <-done:
		return
	}
	select {
	case <-ack:
	case <-done:
	}
}

// send delivers a fire-and-forget command, dropping it if the buffer is full.
func (p *Publisher) send(c command) {
	if p.State() == StateStopped {
		return
	}
	select {
	case p.cmds <- c:
	default:
	}
}

func rateToInterval(msgsPerSec int) time.Duration {
	if msgsPerSec <= 0 {
		return time.Second
	}
	return time.Second / time.Duration(msgsPerSec)
}
