package pubsub

import (
	"sync"

	"github.com/example/iot-platform/internal/bus"
)

// Broker 是一个简单的内存主题发布/订阅 Broker，满足 bus.Broker 接口
type Broker struct {
    mu   sync.RWMutex
    subs map[string][]chan<- bus.Message
}

// NewBroker 创建 Broker
func NewBroker() *Broker {
    return &Broker{
        subs: make(map[string][]chan<- bus.Message),
    }
}

// Subscribe 订阅主题，返回订阅通道由调用方持有
func (b *Broker) Subscribe(topic string, ch chan<- bus.Message) error {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.subs[topic] = append(b.subs[topic], ch)
    return nil
}

// Publish 将消息发布到主题（非阻塞）
func (b *Broker) Publish(topic string, payload []byte) error {
    b.mu.RLock()
    defer b.mu.RUnlock()
    subs := b.subs[topic]
    if len(subs) == 0 {
        return nil
    }
    msg := bus.Message{Topic: topic, Payload: payload}
    for _, ch := range subs {
        // 非阻塞发送
        select {
        case ch <- msg:
        default:
        }
    }
    return nil
}
