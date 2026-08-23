# 修复前故障复现（Docker）

## 项目与标准命令
镜像构建：`docker build -f benzhi.Dockerfile -t wildlifeatlas-010 .`
容器内编译：`go build ./...`

## 环境构建与编译
在本机 arm64 Docker 平台上，镜像构建成功；容器内 `go build ./...` 成功。

## 故障触发步骤
创建一条观测并提交审核，但不批准它，随后请求 `GET /observations/{id}/export`。

## 实际错误输出
提交审核返回 HTTP 200，待审核观测的导出请求也返回 HTTP 200，并返回该记录：
`pending observation was exported`

## 期望行为
尚未审核通过的观测应保持私有；只有批准后，单条导出接口才应返回 HTTP 200。
