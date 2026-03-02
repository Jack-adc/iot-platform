package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSQLiteStore_SaveAndListDevice(t *testing.T) {
    tmpDir := os.TempDir()
    fn := filepath.Join(tmpDir, "iot_test.db")
    // ensure file removed after
    _ = os.Remove(fn)
    defer os.Remove(fn)

    s, err := NewSQLiteStore(fn)
    if err != nil {
        t.Fatalf("open store: %v", err)
    }
    defer s.Close()

    if err := s.SaveDevice("dev1", "Device 1"); err != nil {
        t.Fatalf("save device: %v", err)
    }

    rows, err := s.ListDevices()
    if err != nil {
        t.Fatalf("list devices: %v", err)
    }
    if len(rows) == 0 {
        t.Fatalf("expected at least one device")
    }
    found := false
    for _, r := range rows {
        if r["id"] == "dev1" && r["name"] == "Device 1" {
            found = true
            break
        }
    }
    if !found {
        t.Fatalf("saved device not found in list")
    }

    // Save telemetry should not error
    if err := s.SaveTelemetry("telemetry", []byte("payload")); err != nil {
        t.Fatalf("save telemetry: %v", err)
    }
}
