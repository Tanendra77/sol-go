package main

import (
	"context"
	"time"

	"sol-go/internal/consumer"
	"sol-go/internal/logging"
	"sol-go/internal/manager"
	"sol-go/internal/metrics"
	"sol-go/internal/publisher"
	"sol-go/internal/solace"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	log     *logging.Logger
	pubs    *manager.PublisherManager
	cons    *manager.ConsumerManager
	rates   *metrics.RateTracker
	startAt time.Time
}

func NewApp() *App {
	log := logging.New(2000)
	dial := solace.Dialer(solace.Dial)
	return &App{
		log:   log,
		pubs:  manager.NewPublisherManager(dial, log),
		cons:  manager.NewConsumerManager(dial, log),
		rates: metrics.NewRateTracker(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.startAt = time.Now()
	a.log.Subscribe(func(e logging.Entry) {
		wruntime.EventsEmit(a.ctx, "log:append", e)
	})
	go a.dashboardLoop(ctx)
	a.log.Info("app", "started")
}

func (a *App) dashboardLoop(ctx context.Context) {
	ticker := time.NewTicker(750 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			wruntime.EventsEmit(a.ctx, "metrics:update", a.buildState())
		}
	}
}

func (a *App) buildState() DashboardState {
	now := time.Now()
	combined := map[string]int64{}
	for id, n := range a.pubs.Snapshots() {
		combined["p:"+id] = n
	}
	for id, n := range a.cons.Snapshots() {
		combined["c:"+id] = n
	}
	rates := a.rates.Compute(now, combined)

	var g GlobalState
	g.UptimeSec = now.Sub(a.startAt).Seconds()

	pubViews := a.pubs.Views()
	pubs := make([]InstanceState, 0, len(pubViews))
	for _, v := range pubViews {
		r := rates["p:"+v.ID]
		g.TotalSent += v.Msgs
		g.BytesSent += v.Bytes
		g.TotalErrors += v.Errors
		g.AggRate += r
		if v.State == string(publisher.StateRunning) {
			g.ActivePublishers++
		}
		pubs = append(pubs, InstanceState{
			ID: v.ID, Name: v.Name, Role: "publisher", State: v.State, Mode: v.Mode,
			Topic: v.Topic, ConfigRate: v.ConfigRate, Msgs: v.Msgs, Bytes: v.Bytes,
			Errors: v.Errors, CurrentRate: r, UptimeSec: v.UptimeSec,
		})
	}

	conViews := a.cons.Views()
	cons := make([]InstanceState, 0, len(conViews))
	for _, v := range conViews {
		r := rates["c:"+v.ID]
		g.TotalRecv += v.Msgs
		g.BytesRecv += v.Bytes
		g.TotalErrors += v.Errors
		if v.State == string(consumer.StateRunning) {
			g.ActiveConsumers++
		}
		cons = append(cons, InstanceState{
			ID: v.ID, Name: v.Name, Role: "consumer", State: v.State, Mode: v.Mode,
			Topic: v.Topic, Msgs: v.Msgs, Bytes: v.Bytes, Errors: v.Errors,
			CurrentRate: r, UptimeSec: v.UptimeSec,
		})
	}

	return DashboardState{Publishers: pubs, Consumers: cons, Global: g}
}

func connOf(in ConnInput) solace.ConnectionConfig {
	return solace.ConnectionConfig{
		Host: in.Host, VPN: in.VPN, Username: in.Username,
		Password: in.Password, ClientName: in.ClientName,
	}
}

func (a *App) GetState() DashboardState { return a.buildState() }

func (a *App) RecentLogs() []logging.Entry { return a.log.Recent() }

func (a *App) AddPublisher(req AddPublisherRequest) (string, error) {
	return a.pubs.Add(connOf(req.Conn), publisher.Config{
		Name: req.Name, Topic: req.Topic, Mode: publisher.PayloadMode(req.Mode),
		RateMsgsPerSec: req.RateMsgsPerSec, FixedPayload: req.FixedPayload,
		MinSize: req.MinSize, MaxSize: req.MaxSize,
	})
}

func (a *App) StartPublisher(id string) error             { return a.pubs.Start(id) }
func (a *App) StopPublisher(id string) error              { return a.pubs.Stop(id) }
func (a *App) RemovePublisher(id string) error            { return a.pubs.Remove(id) }
func (a *App) PausePublisher(id string) error             { return a.pubs.Pause(id) }
func (a *App) ResumePublisher(id string) error            { return a.pubs.Resume(id) }
func (a *App) SetPublisherRate(id string, rate int) error { return a.pubs.SetRate(id, rate) }

func (a *App) AddConsumer(req AddConsumerRequest) (string, error) {
	return a.cons.Add(connOf(req.Conn), consumer.Config{Name: req.Name, Topic: req.Topic})
}

func (a *App) StartConsumer(id string) error  { return a.cons.Start(id) }
func (a *App) StopConsumer(id string) error   { return a.cons.Stop(id) }
func (a *App) RemoveConsumer(id string) error { return a.cons.Remove(id) }
func (a *App) PauseConsumer(id string) error  { return a.cons.Pause(id) }
func (a *App) ResumeConsumer(id string) error { return a.cons.Resume(id) }
