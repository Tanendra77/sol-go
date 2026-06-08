package metrics

import (
	"sync/atomic"
	"time"
)

// Counters holds lock-free per-instance counters. The zero value is ready to use.
type Counters struct {
	msgs    atomic.Int64
	bytes   atomic.Int64
	errors  atomic.Int64
	startNs atomic.Int64 // unix nano when started; 0 = not running
}

func (c *Counters) RecordMessage(size int) {
	c.msgs.Add(1)
	c.bytes.Add(int64(size))
}

func (c *Counters) RecordError() { c.errors.Add(1) }

func (c *Counters) MarkStarted() { c.startNs.Store(time.Now().UnixNano()) }
func (c *Counters) MarkStopped() { c.startNs.Store(0) }

// Snapshot is an immutable point-in-time copy of a Counters.
type Snapshot struct {
	Msgs   int64
	Bytes  int64
	Errors int64
	Uptime time.Duration
}

func (c *Counters) Snapshot() Snapshot {
	var up time.Duration
	if start := c.startNs.Load(); start != 0 {
		up = time.Duration(time.Now().UnixNano() - start)
	}
	return Snapshot{
		Msgs:   c.msgs.Load(),
		Bytes:  c.bytes.Load(),
		Errors: c.errors.Load(),
		Uptime: up,
	}
}
