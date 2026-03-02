package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/example/iot-platform/internal/bus"
	"github.com/example/iot-platform/internal/core"
)

type Server struct {
    httpServer *http.Server
    bus        bus.Broker
    dm         *core.DeviceManager
}

func NewServer(b bus.Broker, dm *core.DeviceManager) *Server {
    return &Server{bus: b, dm: dm}
}

func (s *Server) Run(addr string) error {
    mux := http.NewServeMux()
    mux.HandleFunc("/health", s.handleHealth)
    mux.HandleFunc("/devices", s.handleDevices)
    mux.HandleFunc("/publish", s.handlePublish)

    s.httpServer = &http.Server{
        Addr:    addr,
        Handler: mux,
    }
    return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
    if s.httpServer == nil {
        return nil
    }
    return s.httpServer.Shutdown(ctx)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte("OK"))
}

func (s *Server) handleDevices(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        list := s.dm.ListDevices()
        writeJSON(w, list)
    case http.MethodPost:
        var d core.Device
        if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        if d.ID == "" {
            http.Error(w, "missing device id", http.StatusBadRequest)
            return
        }
        if err := s.dm.AddDevice(d); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusCreated)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

type publishRequest struct {
    Topic   string `json:"topic"`
    Payload string `json:"payload"`
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    var req publishRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    // 发布到内存消息总线
    s.bus.Publish(req.Topic, []byte(req.Payload))
    w.WriteHeader(http.StatusAccepted)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    enc := json.NewEncoder(w)
    enc.SetIndent("", "  ")
    if err := enc.Encode(v); err != nil {
        log.Printf("encode json error: %v", err)
    }
}
