# 修复前故障复现（Docker）

## 项目与标准命令
镜像构建：`docker build -f benzhi.Dockerfile -t wildlifeatlas-006 .`
容器内编译：`go build ./...`

## 环境构建与编译
在本机 arm64 Docker 平台上，镜像构建和容器内 `go build ./...` 均成功。

## 故障触发步骤
创建观察记录并提交审核，以 `approve` 决定完成审核，同时提交审核人和审核意见；随后请求同一观察记录的导出接口。

## 实际错误输出
创建、提交、审核和导出请求均返回成功状态，但导出的 JSON 中审核记录为空：
`reviews=<nil>, want one audit review`

## 期望行为
导出结果应保留一条审核审计记录，并包含提交的审核人和审核意见。
