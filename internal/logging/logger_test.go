package logging

import (
	"testing"
	"time"
)

func TestLoggerStoresRecentEntriesAndCapsCapacity(t *testing.T) {
	l := New(3)
	l.Info("pub-1", "started")
	l.Error("pub-1", "boom")
	l.Info("con-1", "subscribed")
	l.Warn("con-1", "slow") // 4th entry, cap is 3

	entries := l.Recent()
	if len(entries) != 3 {
		t.Fatalf("want 3 entries, got %d", len(entries))
	}
	if entries[0].Message != "boom" {
		t.Fatalf("oldest should have been evicted; got first=%q", entries[0].Message)
	}
	if entries[0].Level != LevelError || entries[0].Component != "pub-1" {
		t.Fatalf("unexpected entry: %+v", entries[0])
	}
}

func TestLoggerNotifiesSubscriber(t *testing.T) {
	l := New(10)
	got := make(chan Entry, 1)
	l.Subscribe(func(e Entry) { got <- e })
	l.Info("app", "hello")

	select {
	case e := <-got:
		if e.Message != "hello" || e.Level != LevelInfo {
			t.Fatalf("subscriber got wrong entry: %+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("subscriber was not notified within timeout")
	}
}
