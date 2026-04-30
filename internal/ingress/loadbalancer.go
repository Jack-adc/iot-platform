package ingress

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"
)

// LoadBalancer 提供一个简单的 Round-Robin 负载均衡器，基于 HTTP 目标地址
type LoadBalancer struct {
    targets []string
    idx     uint32
    alive   []uint32
}

// NewLoadBalancer 创建负载均衡器
func NewLoadBalancer(targets []string) *LoadBalancer {
    lb := &LoadBalancer{targets: targets, alive: make([]uint32, len(targets))}
    for i := range lb.alive {
        atomic.StoreUint32(&lb.alive[i], 1)
    }
    return lb
}

// Next returns next available target (round-robin). 如果没有可用目标则返回空字符串。
func (l *LoadBalancer) Next() string {
    n := len(l.targets)
    if n == 0 {
        return ""
    }
    for i := 0; i < n; i++ {
        idx := int(atomic.AddUint32(&l.idx, 1)-1) % n
        if atomic.LoadUint32(&l.alive[idx]) == 1 {
            return l.targets[idx]
        }
    }
    return ""
}

// ProxyRequest 将 http.Request 转发到下一个后端（简易实现，保持 Body 可读）
func (l *LoadBalancer) ProxyRequest(req *http.Request) (*http.Response, error) {
    target := l.Next()
    if target == "" {
        return nil, http.ErrServerClosed
    }
    // 将请求 URL 替换为 target + path
    proxyURL := *req.URL
    proxyURL.Scheme = "http"
    proxyURL.Host = target

    proxyReq, err := http.NewRequestWithContext(req.Context(), req.Method, proxyURL.String(), req.Body)
    if err != nil {
        return nil, err
    }
    proxyReq.Header = req.Header.Clone()
    client := &http.Client{Timeout: 5 * time.Second}
    return client.Do(proxyReq)
}

// StartHealthChecks 周期性检查后端 /health 路径，更新 alive 状态
func (l *LoadBalancer) StartHealthChecks(ctx context.Context, path string, interval time.Duration) {
    if interval == 0 {
        interval = 10 * time.Second
    }
    go func() {
        ticker := time.NewTicker(interval)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                for i, t := range l.targets {
                    alive := uint32(0)
                    resp, err := http.Get("http://" + t + path)
                    if err == nil && resp != nil && resp.StatusCode >= 200 && resp.StatusCode < 500 {
                        alive = 1
                        if resp.Body != nil {
                            resp.Body.Close()
                        }
                    }
                    atomic.StoreUint32(&l.alive[i], alive)
                }
            }
        }
    }()
}
