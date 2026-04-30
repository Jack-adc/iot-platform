# IoT Platform - Minimal Go Prototype

这是基于所提供物联网架构图的一个最小可跑示例（Golang）。目标是快速验证架构要点：接入层（模拟）、消息总线（内存 pub/sub）、数据/设备管理、业务层（规则/处理）与应用层（REST API）。

主要目录
- `cmd/server` - 服务器启动入口
- `internal/pubsub` - 内存消息总线（主题订阅/发布）
- `internal/core` - 设备管理与消息处理
- `internal/api` - HTTP REST API

快速开始

在项目根目录下运行：

```bash
go run ./cmd/server
```

MQTT 代理（协议网关）
-------------------

本项目提供一个简单的 MQTT TCP 代理（透明代理）作为协议网关的一个选项。代理不会解析 MQTT 协议，仅在 TCP 层进行转发，适用于把设备连接本地端口再转发到后端 MQTT Broker 的场景。

环境变量：
- `INGRESS_MQTT_ADDR`：如果设置并非空（例如 `:1883`），服务会启动 MQTT TCP 代理并监听该地址。
- `ENABLE_MQTT_PROXY`：如果设置为 `1` 或 `true`，会在默认端口 `:1883` 启动代理（等价于 `INGRESS_MQTT_ADDR=":1883"`）。
- `UPSTREAMS`：当代理启用且设置了 `UPSTREAMS`（逗号分隔 host:port 列表）时，代理会基于内部负载均衡器选择上游并把连接转发到选中的上游；如果未设置 `UPSTREAMS`，代理会尝试使用 `MQTT_URL` 作为上游地址。

示例（在本机同时运行 mosquitto）：

```bash
# 在背景启动本地 mosquitto
docker run -d --name mosquitto -p 1883:1883 eclipse-mosquitto:2.0

# 启动服务并启用 MQTT 代理（代理转发到 mosquitto）
INGRESS_MQTT_ADDR=":1883" MQTT_URL=tcp://localhost:1883 go run ./cmd/server
```

示例请求

- 健康检查:

```bash
curl http://localhost:8080/health
```

- 新增设备:

```bash
curl -X POST -H "Content-Type: application/json" -d '{"id":"dev1","name":"Sensor 1"}' http://localhost:8080/devices
```

- 列出设备:

```bash
curl http://localhost:8080/devices
```

- 发布消息到主题 (示例：`telemetry`):

```bash
curl -X POST -H "Content-Type: application/json" -d '{"topic":"telemetry","payload":"{\"temp\":25}"}' http://localhost:8080/publish
```

说明
- 这是一个原型实现，旨在尽快验证整体架构与接口。下一步可以：
  - 替换内存 pub/sub 为 Kafka/NATS/Pulsar
  - 添加 MQTT 协议接入（桥接到消息总线）
  - 持久化设备与时序数据（时间序列 DB / 关系 DB）

  Docker & docker-compose
  -----------------------

  项目包含示例 `docker-compose.yml`，将会启动一个 `mosquitto` MQTT Broker 并运行服务。示例：

  ```bash
  docker compose up --build -d

  # 查看日志
  docker compose logs -f iot-server
  ```

  环境变量
  - `MQTT_URL`：MQTT Broker URL（例如 `tcp://mosquitto:1883`）。如果未设置则不启用 MQTT 桥接。
  - `MQTT_CLIENT_ID`：MQTT 客户端 ID（可选）。
  - `MQTT_TLS`：设置为 `1` 启用简单 TLS（跳过证书验证，仅示例用）。
  - `SQLITE_DSN`：SQLite 数据源名称，默认 `./iot.db`（在 docker-compose 中示例为 `/data/iot.db`）。

  MQTT 桥接
  --------

  启动服务时如果设置了 `MQTT_URL`，服务会自动使用 `paho.mqtt.golang` 建立连接并订阅 `#`（示例），把收到的消息桥接到内存消息总线并写入 `telemetry` 表。生产环境请按需限制订阅主题并配置认证/TLS。

  SQLite
  ------

  默认情况下服务会在当前目录创建 `iot.db` 并初始化以下表：

  - `devices(id, name, created_at)`
  - `telemetry(id, topic, payload, ts)`

  你可以把 `SQLITE_DSN` 指向文件路径或使用内存 DB（仅用于测试）:

  ```bash
  SQLITE_DSN=file:test.db?mode=memory&cache=shared go run ./cmd/server
  ```

  测试与本地构建
  ----------------

  在开发机上运行以下命令以安装依赖、运行测试并构建可执行文件：

  ```bash
  go mod tidy
  go test ./...
  go build ./...
  ```

