# 修复前故障复现（Docker）

## 项目与标准命令
镜像构建：`docker build -f benzhi.Dockerfile -t wildlifeatlas-014 .`
容器内编译：`go build ./...`

## 环境构建与编译
在本机 arm64 Docker 平台上，镜像构建成功；容器内 `go build ./...` 成功。

## 故障触发步骤
将 JSON 数据文件配置在一个不可创建的父路径下，向 `POST /observations` 提交一条有效观测，再用同一路径重新启动存储。

## 实际错误输出
定向验证失败，错误为：
`create claimed success despite persistence failure: {"id":"obs-000001",...}`

## 期望行为
无法持久化时创建接口必须返回非成功状态，且不能向客户端返回看似已归档的观测记录。
