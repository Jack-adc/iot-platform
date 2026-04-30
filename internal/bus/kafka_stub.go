//go:build !kafka
// +build !kafka

package bus

import "fmt"

// NewKafkaBroker stub: 当未使用 `-tags kafka` 构建时返回错误提示
func NewKafkaBroker(brokers []string) (Broker, error) {
    return nil, fmt.Errorf("kafka adapter not enabled: build with '-tags kafka' to enable real kafka support")
}
