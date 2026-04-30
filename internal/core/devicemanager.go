package core

import (
	"encoding/json"
	"sync"

	"github.com/example/iot-platform/internal/bus"
	"github.com/example/iot-platform/internal/store"
)

// Device 简单设备结构
type Device struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

// DeviceManager 管理设备并处理来自消息总线的消息
type DeviceManager struct {
    mu      sync.RWMutex
    devices map[string]Device
    msgCh   chan bus.Message
    store   store.Store
}

// NewDeviceManager 创建设备管理器并启动消息处理循环
func NewDeviceManager(s store.Store) *DeviceManager {
    dm := &DeviceManager{
        devices: make(map[string]Device),
        msgCh:   make(chan bus.Message, 256),
        store:   s,
    }
    go dm.loop()
    return dm
}

// MessageChan 返回用于订阅消息的通道
func (d *DeviceManager) MessageChan() chan<- bus.Message {
    return d.msgCh
}

// AddDevice 添加设备（同时写入持久化存储）
func (d *DeviceManager) AddDevice(dev Device) error {
    d.mu.Lock()
    d.devices[dev.ID] = dev
    d.mu.Unlock()
    if d.store != nil {
        return d.store.SaveDevice(dev.ID, dev.Name)
    }
    return nil
}

// ListDevices 列表设备（优先从持久化存储）
func (d *DeviceManager) ListDevices() []Device {
    if d.store != nil {
        rows, err := d.store.ListDevices()
        if err == nil {
            out := make([]Device, 0, len(rows))
            for _, r := range rows {
                out = append(out, Device{ID: r["id"], Name: r["name"]})
            }
            return out
        }
    }
    d.mu.RLock()
    defer d.mu.RUnlock()
    out := make([]Device, 0, len(d.devices))
    for _, v := range d.devices {
        out = append(out, v)
    }
    return out
}

// loop 处理消息：把接收到的 telemetry 写入持久化存储并忽略解析错误
func (d *DeviceManager) loop() {
    for m := range d.msgCh {
        if d.store != nil {                                        
            _ = d.store.SaveTelemetry(m.Topic, m.Payload)
        }
        // 试图解析为 JSON 以便将来扩展规则引擎
        var payload interface{}
        _ = json.Unmarshal(m.Payload, &payload)
    }
}
