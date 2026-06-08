package manager

import (
	"testing"

	"sol-go/internal/logging"
	"sol-go/internal/publisher"
	"sol-go/internal/solace"
)

func TestPublisherManagerAddStartStopRemove(t *testing.T) {
	broker := solace.NewFakeBroker()
	m := NewPublisherManager(broker.Dialer(), logging.New(50))

	id, err := m.Add(solace.ConnectionConfig{Host: "x"}, publisher.Config{
		Name: "p1", Topic: "t/x", Mode: publisher.PayloadFixed, FixedPayload: "h", RateMsgsPerSec: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Views()) != 1 {
		t.Fatalf("want 1 view, got %d", len(m.Views()))
	}

	if err := m.Start(id); err != nil {
		t.Fatal(err)
	}
	if v := m.Views()[0]; v.State != string(publisher.StateRunning) {
		t.Fatalf("want running, got %s", v.State)
	}

	if err := m.Stop(id); err != nil {
		t.Fatal(err)
	}
	if err := m.Remove(id); err != nil {
		t.Fatal(err)
	}
	if len(m.Views()) != 0 {
		t.Fatal("expected empty after remove")
	}
}

func TestPublisherManagerUnknownID(t *testing.T) {
	m := NewPublisherManager(solace.NewFakeBroker().Dialer(), logging.New(10))
	if err := m.Start("nope"); err == nil {
		t.Fatal("expected error for unknown id")
	}
}

func TestPublisherManagerSnapshots(t *testing.T) {
	broker := solace.NewFakeBroker()
	m := NewPublisherManager(broker.Dialer(), logging.New(10))
	id, _ := m.Add(solace.ConnectionConfig{}, publisher.Config{Name: "p", Topic: "t/x", Mode: publisher.PayloadFixed, FixedPayload: "h", RateMsgsPerSec: 10})
	snaps := m.Snapshots()
	if _, ok := snaps[id]; !ok {
		t.Fatal("snapshot missing for added publisher")
	}
}
