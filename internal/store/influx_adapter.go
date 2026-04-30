//go:build influx
// +build influx

package store

import (
	"context"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
)

type influxAdapter struct {
    client influxdb2.Client
    write  api.WriteAPIBlocking
    inner  Store
}

// NewInfluxAdapter 创建一个将 telemetry 写入 Influx 的适配器，并把设备信息委托给 inner Store
func NewInfluxAdapter(url, token, org, bucket string, inner Store) (Store, error) {
    cli := influxdb2.NewClient(url, token)
    write := cli.WriteAPIBlocking(org, bucket)
    return &influxAdapter{client: cli, write: write, inner: inner}, nil
}

func (i *influxAdapter) SaveDevice(id, name string) error {
    if i.inner != nil {
        return i.inner.SaveDevice(id, name)
    }
    return nil
}

func (i *influxAdapter) ListDevices() ([]map[string]string, error) {
    if i.inner != nil {
        return i.inner.ListDevices()
    }
    return nil, nil
}

func (i *influxAdapter) SaveTelemetry(topic string, payload []byte) error {
    // 将 telemetry 写入 Influx
    p := influxdb2.NewPointWithMeasurement("telemetry").AddTag("topic", topic).AddField("payload", string(payload)).SetTime(time.Now())
    return i.write.WritePoint(context.Background(), p)
}

func (i *influxAdapter) Close() error {
    if i.client != nil {
        i.client.Close()
    }
    if i.inner != nil {
        return i.inner.Close()
    }
    return nil
}
