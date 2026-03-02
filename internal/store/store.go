package store

// Store 是设备与时序数据的持久化抽象
type Store interface {
    SaveDevice(id, name string) error
    ListDevices() ([]map[string]string, error)
    SaveTelemetry(topic string, payload []byte) error
    Close() error
}
