package metrics

import (
	"testing"
	"time"
)

func TestRateTrackerComputesPerInstanceRate(t *testing.T) {
	rt := NewRateTracker()
	t0 := time.Unix(0, 0)

	// First call has no prior baseline → rate 0.
	r := rt.Compute(t0, map[string]int64{"a": 100})
	if r["a"] != 0 {
		t.Fatalf("first compute should yield 0, got %v", r["a"])
	}

	// 2s later, +200 msgs → 100 msgs/sec.
	r = rt.Compute(t0.Add(2*time.Second), map[string]int64{"a": 300})
	if r["a"] != 100 {
		t.Fatalf("want 100 msgs/sec, got %v", r["a"])
	}
}

func TestRateTrackerForgetsRemovedInstances(t *testing.T) {
	rt := NewRateTracker()
	t0 := time.Unix(0, 0)
	rt.Compute(t0, map[string]int64{"a": 10})
	r := rt.Compute(t0.Add(time.Second), map[string]int64{}) // "a" gone
	if _, ok := r["a"]; ok {
		t.Fatal("removed instance should not appear in result")
	}
}
