//go:build !nats
// +build !nats

package bus

import "fmt"

// NewNATSBroker stub: 当没有使用 `-tags nats` 构建时，返回不可用错误。
func NewNATSBroker(url string) (Broker, error) {
    return nil, fmt.Errorf("nats adapter not enabled: build with '-tags nats' to enable real nats support")
}
