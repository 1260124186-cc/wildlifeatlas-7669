# wildlifeatlas-7669 Docker 交付说明

## 项目概览
- WildlifeAtlas 是一个本地运行的 Go HTTP 服务，用于记录野外生物观察并在审核后提供结构化检索。它面向调查员、审核员和研究人员，数据保存在内存或本地 JSON 文件中。
- Go module: `example.com/wildlifeatlas`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/wildlifeatlas
```

## Docker 构建

```bash
./build_benzhi_docker.sh wildlifeatlas-7669-benzhi linux/amd64
docker run --rm -it wildlifeatlas-7669-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `30`, `8080`
