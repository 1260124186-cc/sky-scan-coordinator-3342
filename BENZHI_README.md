# sky-scan-coordinator-3342 Docker 交付说明

基于 Go 实现的射电观测编排 Web API 服务，一款后端服务，处理观测会话建立、信号帧接收、质量审阅与结果封存。

## 项目概览
- Sky Scan Coordinator 是一个面向射电观测小组的后端服务，用于编排观测会话、接收信号帧、汇总质量评审，并在满足规则后封存观测摘要。观测操作员通过 HTTP API 建立和激活会话，接收站持续提交帧，科学审阅员提交结论并封存可复核的观测结果。
- Go module: `example.com/sky-scan-coordinator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh sky-scan-coordinator-3342-benzhi linux/amd64
docker run --rm -it sky-scan-coordinator-3342-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`, `18094`
