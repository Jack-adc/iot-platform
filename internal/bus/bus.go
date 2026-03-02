package bus

// Message 是通过总线传递的消息
type Message struct {
    Topic   string
    Payload []byte
}

// Broker 是消息总线的抽象接口
type Broker interface {
    // Publish 向主题发布消息
    Publish(topic string, payload []byte) error
    // Subscribe 订阅主题，消费者通过接收 chan 接收 Message
    Subscribe(topic string, ch chan<- Message) error
}
