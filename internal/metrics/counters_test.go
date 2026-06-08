package metrics

import (
	"sync"
	"testing"
	"time"
)

func TestCountersRecord(t *testing.T) {
	var c Counters
	c.RecordMessage(100)
	c.RecordMessage(50)
	c.RecordError()
	s := c.Snapshot()
	if s.Msgs != 2 || s.Bytes != 150 || s.Errors != 1 {
		t.Fatalf("unexpected snapshot: %+v", s)
	}
}

func TestCountersUptime(t *testing.T) {
	var c Counters
	if c.Snapshot().Uptime != 0 {
		t.Fatal("uptime should be 0 before start")
	}
	c.MarkStarted()
	time.Sleep(10 * time.Millisecond)
	if c.Snapshot().Uptime <= 0 {
		t.Fatal("uptime should be > 0 after start")
	}
	c.MarkStopped()
	if c.Snapshot().Uptime != 0 {
		t.Fatal("uptime should be 0 after stop")
	}
}

func TestCountersConcurrentWritesAreRaceSafe(t *testing.T) {
	var c Counters
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.RecordMessage(1)
			}
		}()
	}
	wg.Wait()
	if got := c.Snapshot().Msgs; got != 50000 {
		t.Fatalf("want 50000 msgs, got %d", got)
	}
}
