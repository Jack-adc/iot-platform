package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/iot-platform/internal/api"
	"github.com/example/iot-platform/internal/broker"
	"github.com/example/iot-platform/internal/bus"
	"github.com/example/iot-platform/internal/core"
	"github.com/example/iot-platform/internal/ingress"
	"github.com/example/iot-platform/internal/pubsub"
	"github.com/example/iot-platform/internal/store"
)

func main() {
	// 根据环境变量 BUS_TYPE 选择消息总线（memory | nats）
	var brokerImpl bus.Broker
	busType := os.Getenv("BUS_TYPE")
	if busType == "nats" {
		natsURL := os.Getenv("NATS_URL")
		if natsURL == "" {
			natsURL = "nats://localhost:4222"
		}
		nb, err := bus.NewNATSBroker(natsURL)
		if err != nil {
			log.Printf("nats broker unavailable: %v, falling back to memory", err)
			brokerImpl = pubsub.NewBroker()
		} else {
			brokerImpl = nb
		}
	} else {
		// 默认使用内存 broker
		brokerImpl = pubsub.NewBroker()
	}

	// 初始化持久化（SQLite），默认文件 ./iot.db，可通过 env `SQLITE_DSN` 覆盖
	dsn := os.Getenv("SQLITE_DSN")
	if dsn == "" {
		dsn = "./iot.db"
	}
	baseStore, err := store.NewSQLiteStore(dsn)
	if err != nil {
		log.Fatalf("failed init sqlite store: %v", err)
	}
	var finalStore store.Store = baseStore

	// 如果配置了 InfluxDB，则包装适配器（需要使用 -tags influx 构建）
	influxURL := os.Getenv("INFLUX_URL")
	if influxURL != "" {
		influxToken := os.Getenv("INFLUX_TOKEN")
		influxOrg := os.Getenv("INFLUX_ORG")
		influxBucket := os.Getenv("INFLUX_BUCKET")
		if influxBucket == "" {
			influxBucket = "iot"
		}
		ia, err := store.NewInfluxAdapter(influxURL, influxToken, influxOrg, influxBucket, baseStore)
		if err != nil {
			log.Printf("influx adapter unavailable: %v, continuing with sqlite only", err)
		} else {
			finalStore = ia
		}
	}
	defer finalStore.Close()

	// 初始化设备管理（订阅 telemetry 主题示例）并传入 store
	dm := core.NewDeviceManager(finalStore)
	brokerImpl.Subscribe("telemetry", dm.MessageChan())

	// 如果设置了 MQTT_URL，则启动 MQTT 桥接
	mqttURL := os.Getenv("MQTT_URL")
	var mqttClient interface{ Disconnect(quiesce uint) }
	if mqttURL != "" {
		clientID := os.Getenv("MQTT_CLIENT_ID")
		if clientID == "" {
			clientID = "iot-bridge"
		}
		mc, err := broker.ConnectMQTT(mqttURL, clientID, brokerImpl)
		if err != nil {
			log.Printf("failed connect mqtt: %v", err)
		} else {
			mqttClient = mc
		}
	}

	// 初始化 HTTP API
	srv := api.NewServer(brokerImpl, dm)

	// 启动接入层（协议网关 + 负载均衡）
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := ingress.StartDefault(ctx, brokerImpl); err != nil {
		log.Printf("failed start ingress: %v", err)
	}

	// 启动服务器
	go func() {
		if err := srv.Run(":8080"); err != nil {
			log.Fatalf("server run error: %v", err)
		}
	}()

	log.Printf("IoT prototype running on :8080")

	// 优雅退出
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop 

	ctxShut, cancelShut := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShut()

	if err := srv.Shutdown(ctxShut); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	if mqttClient != nil {
		mqttClient.Disconnect(250)
	}

	log.Println("server stopped")
}
