package ingress

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/example/iot-platform/internal/bus"
)

// Gateway 支持多种接入协议（HTTP、TCP JSON-lines），并把消息桥接到消息总线（bus.Broker）
type Gateway struct {
    bus bus.Broker
}

// NewGateway 创建网关
func NewGateway(b bus.Broker) *Gateway {
    return &Gateway{bus: b}
}

// StartHTTP 启动一个 HTTP 接入点，提供 /ingest 接口用于上报设备数据
func (g *Gateway) StartHTTP(addr string, lb *LoadBalancer) error {
    mux := http.NewServeMux()
    mux.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
            return
        }
        // 简单协议：{"topic":"telemetry","payload":{...}}
        var m struct {
            Topic   string          `json:"topic"`
            Payload json.RawMessage `json:"payload"`
        }
        if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        // 如果配置了负载均衡器并且 upstreams 可用，转发请求到后端进行进一步处理
        if lb != nil {
            // Reset body by re-encoding the same payload into a new reader
            // Note: for large payloads this is not optimal but acceptable for prototype
            r2 := r.Clone(r.Context())
            r.Body = io.NopCloser(strings.NewReader(string(json.RawMessage(json.RawMessage(m.Payload)))))
            resp, err := lb.ProxyRequest(r2)
            if err == nil {
                if resp.Body != nil {
                    defer resp.Body.Close()
                }
                w.WriteHeader(resp.StatusCode)
                io.Copy(w, resp.Body)
                return
            }
            // otherwise continue locally
            log.Printf("lb proxy failed: %v", err)
        }

        // 直接发布到消息总线
        if err := g.bus.Publish(m.Topic, m.Payload); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusAccepted)
    })

    // health
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte("OK"))
    })

    srv := &http.Server{Addr: addr, Handler: mux}
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Printf("gateway http error: %v", err)
        }
    }()
    return nil
}

// StartTCP 启动一个 TCP 监听器，接收 newline-delimited JSON，格式同 /ingest
func (g *Gateway) StartTCP(addr string) error {
    ln, err := net.Listen("tcp", addr)
    if err != nil {
        return err
    }
    go func() {
        for {
            conn, err := ln.Accept()
            if err != nil {
                log.Printf("tcp accept error: %v", err)
                continue
            }
            go g.handleConn(conn)
        }
    }()
    return nil
}

func (g *Gateway) handleConn(conn net.Conn) {
    defer conn.Close()
    scanner := bufio.NewScanner(conn)
    for scanner.Scan() {
        line := scanner.Bytes()
        var m struct {
            Topic   string          `json:"topic"`
            Payload json.RawMessage `json:"payload"`
        }
        if err := json.Unmarshal(line, &m); err != nil {
            log.Printf("invalid payload from %s: %v", conn.RemoteAddr(), err)
            continue
        }
        if err := g.bus.Publish(m.Topic, m.Payload); err != nil {
            log.Printf("publish error: %v", err)
        }
    }
    if err := scanner.Err(); err != nil {
        log.Printf("conn scanner error: %v", err)
    }
}

// StartMQTTProxy 启动一个简单的 TCP 代理，用于把本地 MQTT 客户端连接转发到上游 MQTT Broker。
// 它不会解析 MQTT 协议，只在 TCP 层做透明代理；当配置了上游负载均衡器时使用 lb.Next() 选择上游。
func (g *Gateway) StartMQTTProxy(listenAddr string, lb *LoadBalancer) error {
    ln, err := net.Listen("tcp", listenAddr)
    if err != nil {
        return err
    }
    log.Printf("mqtt proxy listening on %s", listenAddr)
    go func() {
        for {
            conn, err := ln.Accept()
            if err != nil {
                log.Printf("mqtt proxy accept error: %v", err)
                continue
            }
            go func(c net.Conn) {
                defer c.Close()
                var upstream string
                if lb != nil {
                    upstream = lb.Next()
                }
                if upstream == "" {
                    // fallback to MQTT_URL env if provided
                    upstream = os.Getenv("MQTT_URL")
                }
                if upstream == "" {
                    log.Printf("no upstream configured for mqtt proxy; closing connection")
                    return
                }
                // ensure upstream has host:port format
                if !strings.Contains(upstream, ":") {
                    upstream = upstream + ":1883"
                }
                upConn, err := net.DialTimeout("tcp", upstream, 5*time.Second)
                if err != nil {
                    log.Printf("mqtt proxy dial upstream %s error: %v", upstream, err)
                    return
                }
                defer upConn.Close()
                // pipe client <-> upstream
                done := make(chan struct{})
                go func() {
                    io.Copy(upConn, c)
                    done <- struct{}{}
                }()
                go func() {
                    io.Copy(c, upConn)
                    done <- struct{}{}
                }()
                <-done
            }(conn)
        }
    }()
    return nil
}

// helper to get env var with default
func envOr(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

// StartDefault 启动默认的 ingress 服务（地址从 env 读取）
func StartDefault(ctx context.Context, b bus.Broker) error {
    gw := NewGateway(b)
    httpAddr := envOr("INGRESS_HTTP_ADDR", ":8081")
    tcpAddr := envOr("INGRESS_TCP_ADDR", ":9000")
    // 可选的上游负载均衡器配置
    var lb *LoadBalancer
    ups := os.Getenv("UPSTREAMS")
    if ups != "" {
        parts := strings.Split(ups, ",")
        lb = NewLoadBalancer(parts)
        lb.StartHealthChecks(ctx, "/health", 10*time.Second)
    }
    if err := gw.StartHTTP(httpAddr, lb); err != nil {
        return err
    }
    if err := gw.StartTCP(tcpAddr); err != nil {
        return err
    }
    // 可选 MQTT TCP 代理：当 INGRESS_MQTT_ADDR 设置时启动
    mqttAddr := os.Getenv("INGRESS_MQTT_ADDR")
    if mqttAddr == "" {
        mqttAddr = os.Getenv("ENABLE_MQTT_PROXY")
    }
    // 如果 INGRESS_MQTT_ADDR 非空（或 ENABLE_MQTT_PROXY=1），启用 MQTT 代理
    if mqttAddr != "" {
        // mqtt proxy address can be set explicitly via INGRESS_MQTT_ADDR, default :1883
        if mqttAddr == "1" || mqttAddr == "true" {
            mqttAddr = ":1883"
        }
        go func() {
            if err := gw.StartMQTTProxy(mqttAddr, lb); err != nil {
                log.Printf("mqtt proxy error: %v", err)
            }
        }()
    }
    return nil
}
