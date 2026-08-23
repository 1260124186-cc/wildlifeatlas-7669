# 修复前故障复现（Docker）

## 项目与标准命令
镜像构建：`docker build -f benzhi.Dockerfile -t wildlifeatlas-002 .`
容器内编译：`go build ./...`

## 环境构建与编译
在本机 arm64 Docker 平台上，镜像构建和容器内 `go build ./...` 均成功。

## 故障触发步骤
使用已取消的请求上下文向观察记录创建接口发送有效 JSON，并在请求返回后查询存储中的记录数量。

## 实际错误输出
请求已被取消，但存储计数为 `1`；日志显示创建请求返回 HTTP 201：
`{"method":"POST","path":"/observations","status":201}`

## 期望行为
取消的创建请求不应写入内存或磁盘，存储中的记录数量应保持为 `0`。
