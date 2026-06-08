package publisher

import (
	"runtime"
	"testing"
	"time"

	"sol-go/internal/logging"
	"sol-go/internal/metrics"
	"sol-go/internal/solace"
)

func newTestPublisher(t *testing.T, broker *solace.FakeBroker, cfg Config) (*Publisher, *metrics.Counters) {
	t.Helper()
	var c metrics.Counters
	p := New("pub-1", cfg, solace.ConnectionConfig{Host: "x"}, broker.Dialer(), &c, logging.New(10))
	return p, &c
}

func TestPublisherPublishesAtConfiguredRate(t *testing.T) {
	broker := solace.NewFakeBroker()
	sub, _ := broker.Dialer()(solace.ConnectionConfig{})
	recv, _ := sub.NewReceiver("t/x")

	p, c := newTestPublisher(t, broker, Config{
		Topic: "t/x", Mode: PayloadFixed, FixedPayload: "hi", RateMsgsPerSec: 100,
	})
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	defer p.Stop()

	time.Sleep(250 * time.Millisecond)
	p.Pause()

	if c.Snapshot().Msgs == 0 {
		t.Fatal("expected some messages published")
	}
	select {
	case m := <-recv.Messages():
		if string(m.Payload) != "hi" {
			t.Fatalf("unexpected payload %q", m.Payload)
		}
	default:
		t.Fatal("subscriber received nothing")
	}
}

func TestPublisherPauseResume(t *testing.T) {
	broker := solace.NewFakeBroker()
	p, c := newTestPublisher(t, broker, Config{Topic: "t/x", Mode: PayloadFixed, FixedPayload: "h", RateMsgsPerSec: 200})
	p.Start()
	defer p.Stop()

	time.Sleep(100 * time.Millisecond)
	p.Pause()
	if p.State() != StatePaused {
		t.Fatalf("want paused, got %s", p.State())
	}
	after := c.Snapshot().Msgs
	time.Sleep(100 * time.Millisecond)
	if c.Snapshot().Msgs != after {
		t.Fatal("publisher kept publishing while paused")
	}
	p.Resume()
	time.Sleep(100 * time.Millisecond)
	if c.Snapshot().Msgs <= after {
		t.Fatal("publisher did not resume")
	}
}

func TestPublisherStopIsLeakFree(t *testing.T) {
	broker := solace.NewFakeBroker()
	base := runtime.NumGoroutine()
	for i := 0; i < 20; i++ {
		p, _ := newTestPublisher(t, broker, Config{Topic: "t/x", Mode: PayloadFixed, FixedPayload: "h", RateMsgsPerSec: 50})
		p.Start()
		p.Stop()
	}
	time.Sleep(100 * time.Millisecond)
	if got := runtime.NumGoroutine(); got > base+2 {
		t.Fatalf("goroutine leak: base=%d now=%d", base, got)
	}
}
