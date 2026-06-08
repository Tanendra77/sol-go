package consumer

import (
	"runtime"
	"testing"
	"time"

	"sol-go/internal/logging"
	"sol-go/internal/metrics"
	"sol-go/internal/solace"
)

func TestConsumerCountsReceivedMessages(t *testing.T) {
	broker := solace.NewFakeBroker()
	var c metrics.Counters
	cons := New("con-1", Config{Topic: "t/>"}, solace.ConnectionConfig{}, broker.Dialer(), &c, logging.New(10))
	if err := cons.Start(); err != nil {
		t.Fatal(err)
	}
	defer cons.Stop()

	// Publish via a separate session into the fake broker.
	pubSess, _ := broker.Dialer()(solace.ConnectionConfig{})
	pub, _ := pubSess.NewPublisher()
	for i := 0; i < 5; i++ {
		pub.Publish("t/x", []byte("data"))
	}

	deadline := time.After(time.Second)
	for c.Snapshot().Msgs < 5 {
		select {
		case <-deadline:
			t.Fatalf("only received %d/5", c.Snapshot().Msgs)
		case <-time.After(5 * time.Millisecond):
		}
	}
	if c.Snapshot().Bytes != 5*4 {
		t.Fatalf("want 20 bytes, got %d", c.Snapshot().Bytes)
	}
}

func TestConsumerStopIsLeakFree(t *testing.T) {
	broker := solace.NewFakeBroker()
	base := runtime.NumGoroutine()
	for i := 0; i < 20; i++ {
		var c metrics.Counters
		cons := New("con", Config{Topic: "t/>"}, solace.ConnectionConfig{}, broker.Dialer(), &c, logging.New(10))
		cons.Start()
		cons.Stop()
	}
	time.Sleep(100 * time.Millisecond)
	if got := runtime.NumGoroutine(); got > base+2 {
		t.Fatalf("goroutine leak: base=%d now=%d", base, got)
	}
}
