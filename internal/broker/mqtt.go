package broker

import (
	"crypto/tls"
	"log"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/example/iot-platform/internal/bus"
)

// ConnectMQTT 连接到 MQTT Broker 并将收到的消息桥接到内存 pubsub Broker。
// brokerURL 例如 tcp://localhost:1883，clientID 例如 iot-bridge
func ConnectMQTT(brokerURL, clientID string, b bus.Broker) (mqtt.Client, error) {
    opts := mqtt.NewClientOptions()
    opts.AddBroker(brokerURL)
    opts.SetClientID(clientID)
    opts.SetAutoReconnect(true)
    opts.SetConnectRetry(true)
    // 如果需要 TLS，根据环境变量简单支持
    if os.Getenv("MQTT_TLS") == "1" {
        opts.SetTLSConfig(&tls.Config{InsecureSkipVerify: true})
    }
    opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
        // 将 MQTT 消息写入消息总线
        _ = b.Publish(msg.Topic(), msg.Payload())
    })

    client := mqtt.NewClient(opts)
    if token := client.Connect(); token.Wait() && token.Error() != nil {
        return nil, token.Error()
    }

    // 订阅所有主题根（示例，生产中请限制主题）
    if token := client.Subscribe("#", 0, nil); token.WaitTimeout(5*time.Second) && token.Error() != nil {
        log.Printf("mqtt subscribe error: %v", token.Error())
    }
    return client, nil
}
