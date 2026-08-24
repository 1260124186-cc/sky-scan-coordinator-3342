# Sky Scan Coordinator

Sky Scan Coordinator 是一个面向射电观测小组的后端服务，用于编排观测会话、接收信号帧、汇总质量评审，并在满足规则后封存观测摘要。观测操作员通过 HTTP API 建立和激活会话，接收站持续提交帧，科学审阅员提交结论并封存可复核的观测结果。

## 模块

- `cmd/server`：HTTP 服务入口。
- `internal/api`：路由、请求解码和 JSON 响应。
- `internal/domain`：观测会话、信号帧、审阅与质量规则。
- `internal/store`：线程安全内存仓库、事件历史和快照。
- `internal/service`：跨模块工作流、质量计算和归档策略。
- `internal/telemetry`：运行事件与计数快照。

## 运行

```bash
SKY_SCAN_ADDR=127.0.0.1:18094 go run ./cmd/server
go build ./...
go test ./...
```

服务默认监听 `127.0.0.1:8080`，可用 `SKY_SCAN_ADDR` 覆盖。健康检查为 `GET /healthz`。

## API 概览

- `POST /observations` 创建观测会话。
- `POST /observations/{id}/activate` 启动会话。
- `POST /observations/{id}/frames` 提交信号帧。
- `POST /observations/{id}/reviews` 提交审阅。
- `POST /observations/{id}/seal` 封存观测摘要。
- `GET /observations/{id}` 获取当前会话。
- `GET /observations/{id}/report` 获取质量报告。
