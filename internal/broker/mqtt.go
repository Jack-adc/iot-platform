package broker

import (
	"crypto/tls"
	"log"
	"os"
	"strings"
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
    // 用户名/密码
    if u := os.Getenv("MQTT_USER"); u != "" {
        opts.SetUsername(u)
        if p := os.Getenv("MQTT_PASS"); p != "" {
            opts.SetPassword(p)
        }
    }
    // 如果需要 TLS，根据环境变量简单支持（仅示例：InsecureSkipVerify）
    if os.Getenv("MQTT_TLS") == "1" {
        opts.SetTLSConfig(&tls.Config{InsecureSkipVerify: true})
    }

    // 主题白名单（逗号分隔），空或 '*' 表示不做限制
    topicAllow := os.Getenv("MQTT_TOPIC_ALLOW")

    opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
        topic := msg.Topic()
        if topicAllow != "" && topicAllow != "*" {
            allowed := false
            for _, t := range strings.Split(topicAllow, ",") {
                if t == topic {
                    allowed = true
                    break
                }
            }
            if !allowed {
                return
            }
        }
        // 将 MQTT 消息写入消息总线
        _ = b.Publish(topic, msg.Payload())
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
