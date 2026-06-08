package publisher

import (
	"context"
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
	ack  chan struct{} // closed by run() after processing; nil means fire-and-forget
}

type Publisher struct {
	id      string
	cfg     Config
	conn    solace.ConnectionConfig
	dial    solace.Dialer
	metrics *metrics.Counters
	log     *logging.Logger

	cmds   chan command
	cancel context.CancelFunc
	done   chan struct{}

	mu    sync.RWMutex
	state State
}

func New(id string, cfg Config, conn solace.ConnectionConfig, dial solace.Dialer, m *metrics.Counters, log *logging.Logger) *Publisher {
	return &Publisher{
		id: id, cfg: cfg, conn: conn, dial: dial, metrics: m, log: log,
		cmds: make(chan command, 8), state: StateStopped,
	}
}

func (p *Publisher) ID() string     { return p.id }
func (p *Publisher) Config() Config { return p.cfg }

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
	gen, err := newGenerator(p.cfg)
	if err != nil {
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
	p.cancel = cancel
	p.done = make(chan struct{})
	p.metrics.MarkStarted()
	p.setState(StateRunning)
	p.log.Info(p.id, "started")
	go p.run(ctx, session, pub, gen)
	return nil
}

func (p *Publisher) run(ctx context.Context, session solace.Session, pub solace.Publisher, gen generator) {
	defer close(p.done)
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
			switch c.kind {
			case cmdPause:
				paused = true
				p.setState(StatePaused)
				p.log.Info(p.id, "paused")
			case cmdResume:
				paused = false
				p.setState(StateRunning)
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
	if p.cancel == nil {
		return
	}
	p.cancel()
	<-p.done
	p.cancel = nil
	p.metrics.MarkStopped()
	p.setState(StateStopped)
	p.log.Info(p.id, "stopped")
}

func (p *Publisher) Pause() {
	ack := make(chan struct{})
	p.sendSync(command{kind: cmdPause, ack: ack})
}

func (p *Publisher) Resume() {
	ack := make(chan struct{})
	p.sendSync(command{kind: cmdResume, ack: ack})
}

func (p *Publisher) SetRate(msgsPerSec int) {
	p.send(command{kind: cmdSetRate, rate: msgsPerSec})
}

// sendSync sends a command and waits for the run goroutine to process it.
func (p *Publisher) sendSync(c command) {
	if p.State() == StateStopped {
		return
	}
	p.cmds <- c
	<-c.ack
}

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
