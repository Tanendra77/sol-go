package solace

import (
	"testing"
	"time"
)

func TestFakeRoundTripsPublishToSubscriber(t *testing.T) {
	broker := NewFakeBroker()
	dial := broker.Dialer()

	pubSession, err := dial(ConnectionConfig{Host: "x"})
	if err != nil {
		t.Fatal(err)
	}
	conSession, err := dial(ConnectionConfig{Host: "x"})
	if err != nil {
		t.Fatal(err)
	}

	recv, err := conSession.NewReceiver("trade/abc")
	if err != nil {
		t.Fatal(err)
	}
	pub, err := pubSession.NewPublisher()
	if err != nil {
		t.Fatal(err)
	}

	if err := pub.Publish("trade/abc", []byte("hello")); err != nil {
		t.Fatal(err)
	}

	select {
	case m := <-recv.Messages():
		if string(m.Payload) != "hello" || m.Topic != "trade/abc" {
			t.Fatalf("unexpected message: %+v", m)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for message")
	}
}

func TestFakeDialerCanReturnError(t *testing.T) {
	broker := NewFakeBroker()
	broker.FailDial = true
	if _, err := broker.Dialer()(ConnectionConfig{}); err == nil {
		t.Fatal("expected dial error")
	}
}
