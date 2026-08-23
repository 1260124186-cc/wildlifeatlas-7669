# 修复前故障复现（Docker）

## 项目与标准命令
镜像构建：`docker build -f benzhi.Dockerfile -t wildlifeatlas-003 .`
容器内编译：`go build ./...`
并发校验：`go test -race -count=1`

## 环境构建与编译
在本机 arm64 Docker 平台上，镜像构建和容器内 `go build ./...` 均成功。

## 故障触发步骤
并发发送多次有效的观察创建请求，并检查生成 ID 是否唯一，同时启用 Go race 检测器。

## 实际错误输出
race 检测器报告 `DATA RACE`，并发创建过程中出现重复 ID：
`duplicate id "obs-000007"`
随后测试以 `FAIL` 结束并报告 `race detected during execution of test`。

## 期望行为
并发创建应为每条记录生成唯一 ID，所有请求均应完整保存，且 `go test -race` 不应报告数据竞争。
