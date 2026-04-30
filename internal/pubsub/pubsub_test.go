//go:build !windows
// +build !windows

package pubsub

import (
	"testing"
	"time"

	"github.com/example/iot-platform/internal/bus"
)

func TestBrokerPublishSubscribe(t *testing.T) {
	b := NewBroker()
	ch := make(chan bus.Message, 1)
	b.Subscribe("test-topic", ch)

	payload := []byte("hello")
	b.Publish("test-topic", payload)

	select {
	case msg := <-ch:
		if string(msg.Payload) != string(payload) {
			t.Fatalf("unexpected payload: %s", string(msg.Payload))
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for message")
	}
}
