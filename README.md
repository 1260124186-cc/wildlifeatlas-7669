# WildlifeAtlas

WildlifeAtlas 是一个本地运行的 Go HTTP 服务，用于记录野外生物观察并在审核后提供结构化检索。它面向调查员、审核员和研究人员，数据保存在内存或本地 JSON 文件中。

## 运行

```bash
go run ./cmd/wildlifeatlas --addr 127.0.0.1:8080 --data ./wildlifeatlas.json
```

服务默认提供 `GET /healthz`、观察记录创建和生命周期接口，以及 `/collections/export` JSON 导出接口。生产运行不依赖外部服务。

## 测试

```bash
go build ./...
go test ./...
```

## 目录

- `cmd/wildlifeatlas`：HTTP 服务入口
- `internal/domain`：观察、物种、样地和审核规则
- `internal/storage`：线程安全内存仓库与 JSON 持久化
- `internal/catalog`：观察录入、审核和检索用例
- `internal/httpapi`：路由、请求解码和响应编码
- `internal/config`：命令行参数
- `internal/observability`：请求日志与指标
