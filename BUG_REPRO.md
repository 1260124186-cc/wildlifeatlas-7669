# 修复前故障复现（Docker）

## 项目与标准命令
镜像构建：`docker build -f benzhi.Dockerfile -t wildlifeatlas-001 .`
容器内编译：`go build ./...`

## 环境构建与编译
在本机 arm64 Docker 平台上，基于官方 Go 1.26.2 镜像构建成功；容器内 `go build ./...` 成功。

## 故障触发步骤
创建一条有效的野外观察记录，提交审核，再以 `approve` 决定完成审核，最后请求该记录的导出接口。

## 实际错误输出
审核请求返回 HTTP 200，但导出请求返回：
`HTTP/1.1 409 Conflict`
`{"error":"observation is not published"}`

## 期望行为
审核批准成功后，记录应进入已发布状态，导出接口应返回 HTTP 200 和该观察记录。
