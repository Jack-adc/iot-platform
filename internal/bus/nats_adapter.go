//go:build nats
// +build nats

package bus

import (
	"fmt"

	nats "github.com/nats-io/nats.go"
)

type natsBroker struct {
    nc *nats.Conn
}

// NewNATSBroker 连接 NATS 并返回实现了 Broker 的对象
func NewNATSBroker(url string) (Broker, error) {
    nc, err := nats.Connect(url)
    if err != nil {
        return nil, fmt.Errorf("nats connect: %w", err)
    }
    return &natsBroker{nc: nc}, nil
}

func (n *natsBroker) Publish(topic string, payload []byte) error {
    return n.nc.Publish(topic, payload)
}

func (n *natsBroker) Subscribe(topic string, ch chan<- Message) error {
    _, err := n.nc.Subscribe(topic, func(m *nats.Msg) {
        // best-effort, non-blocking send: use goroutine to avoid blocking nats client
        go func() {
            ch <- Message{Topic: m.Subject, Payload: m.Data}
        }()
    })
    return err
}
