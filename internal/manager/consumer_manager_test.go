package manager

import (
	"testing"

	"sol-go/internal/consumer"
	"sol-go/internal/logging"
	"sol-go/internal/solace"
)

func TestConsumerManagerAddStartStopRemove(t *testing.T) {
	broker := solace.NewFakeBroker()
	m := NewConsumerManager(broker.Dialer(), logging.New(50))

	id, err := m.Add(solace.ConnectionConfig{Host: "x"}, consumer.Config{Name: "c1", Topic: "t/>"})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Views()) != 1 {
		t.Fatalf("want 1 view, got %d", len(m.Views()))
	}
	if err := m.Start(id); err != nil {
		t.Fatal(err)
	}
	if v := m.Views()[0]; v.State != string(consumer.StateRunning) {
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
