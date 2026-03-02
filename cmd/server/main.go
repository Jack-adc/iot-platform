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
	"github.com/example/iot-platform/internal/pubsub"
	"github.com/example/iot-platform/internal/store"
)

func main() {
	// 初始化内存消息总线（实现 bus.Broker 接口）
	busImpl := pubsub.NewBroker()
	var bus bus.Broker = busImpl

	// 初始化持久化（SQLite），默认文件 ./iot.db，可通过 env `SQLITE_DSN` 覆盖
	dsn := os.Getenv("SQLITE_DSN")
	if dsn == "" {
		dsn = "./iot.db"
	}
	store, err := store.NewSQLiteStore(dsn)
	if err != nil {
		log.Fatalf("failed init sqlite store: %v", err)
	}
	defer store.Close()

	// 初始化设备管理（订阅 telemetry 主题示例）并传入 store
	dm := core.NewDeviceManager(store)
	bus.Subscribe("telemetry", dm.MessageChan())

	// 如果设置了 MQTT_URL，则启动 MQTT 桥接
	mqttURL := os.Getenv("MQTT_URL")
	var mqttClient interface{ Disconnect(quiesce uint) }
	if mqttURL != "" {
		clientID := os.Getenv("MQTT_CLIENT_ID")
		if clientID == "" {
			clientID = "iot-bridge"
		}
		mc, err := broker.ConnectMQTT(mqttURL, clientID, bus)
		if err != nil {
			log.Printf("failed connect mqtt: %v", err)
		} else {
			mqttClient = mc
		}
	}

	// 初始化 HTTP API
	srv := api.NewServer(bus, dm)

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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	if mqttClient != nil {
		mqttClient.Disconnect(250)
	}

	log.Println("server stopped")
}
