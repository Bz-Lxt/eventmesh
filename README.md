# eventmesh

本机事件路由网关。`docker compose up --build -d` 后访问 http://127.0.0.1:18109/ 。

时钟 Asia/Shanghai。路由表与投递状态落在 SQLite 与 WAL，进程被杀死后重开同目录可重放恢复。

## 构建 / 运行 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```

## HTTP

- `GET /health` 健康探针
- `POST /v1/events` 发布事件 `{"topic","body"}`
- `GET /v1/events` 事件列表
- `GET /v1/events/{id}` 事件详情与投递
- `POST /v1/routes` 登记路由 `{"topic","sink"}`
- `GET /v1/routes` 路由列表
- `POST /v1/retry` 重试未确认投递
- `GET /v1/dead` 死信列表
- `POST /v1/ack` 确认投递 `{"id"}`
- `GET /` 运维页
