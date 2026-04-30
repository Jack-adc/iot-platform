//go:build kafka
// +build kafka

package bus

import (
	"fmt"

	sarama "github.com/IBM/sarama"
)

type kafkaBroker struct {
    producer sarama.SyncProducer
    consumer sarama.Consumer
}

func NewKafkaBroker(brokers []string) (Broker, error) {
    cfg := sarama.NewConfig()
    cfg.Producer.Return.Successes = true
    cfg.Version = sarama.V2_1_0_0
    prod, err := sarama.NewSyncProducer(brokers, cfg)
    if err != nil {
        return nil, fmt.Errorf("kafka producer: %w", err)
    }
    cons, err := sarama.NewConsumer(brokers, cfg)
    if err != nil {
        prod.Close()
        return nil, fmt.Errorf("kafka consumer: %w", err)
    }
    return &kafkaBroker{producer: prod, consumer: cons}, nil
}

func (k *kafkaBroker) Publish(topic string, payload []byte) error {
    msg := &sarama.ProducerMessage{Topic: topic, Value: sarama.ByteEncoder(payload)}
    _, _, err := k.producer.SendMessage(msg)
    return err
}

func (k *kafkaBroker) Subscribe(topic string, ch chan<- Message) error {
    // Simple consumer per partition - for prototype only
    partitions, err := k.consumer.Partitions(topic)
    if err != nil {
        return err
    }
    for _, p := range partitions {
        pc, err := k.consumer.ConsumePartition(topic, p, sarama.OffsetNewest)
        if err != nil {
            return err
        }
        go func(pc sarama.PartitionConsumer) {
            for msg := range pc.Messages() {
                ch <- Message{Topic: msg.Topic, Payload: msg.Value}
            }
        }(pc)
    }
    return nil
}
