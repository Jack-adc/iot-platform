//go:build !influx
// +build !influx

package store

import "fmt"

func NewInfluxAdapter(url, token, org, bucket string, inner Store) (Store, error) {
    return nil, fmt.Errorf("influx adapter not enabled: build with '-tags influx' to enable InfluxDB support")
}
