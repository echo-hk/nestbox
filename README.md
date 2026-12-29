# Nestbox

基于 Kubernetes 的轻量级 Agent 沙箱系统：提前备好隔离环境，Agent 来了直接领，用完回收。

> 名字取自"巢箱"：人先把木箱搭好，鸟来了就能住。

**当前状态：刚建好项目骨架，还没有任何功能。** 进度见 [ROADMAP.md](ROADMAP.md)。

## 要解决的问题

Agent 会执行模型生成的代码，需要隔离；临时起容器太慢，一直开着又浪费。

| 需求 | 做法 |
|---|---|
| 安全 | 每个任务一个独立沙箱，用 gVisor 隔离 |
| 快 | 预热池提前备好空闲沙箱 |
| 省 | 按请求量调整预热池大小 |

## 计划中的结构

```
Agent ──HTTP API──> nestbox-api ──加锁领取──> K8s API Server
                                                 ▲
                              nestbox-controller ┘ 对账：补足预热池、创建和回收 Pod
```

Agent 只调用 HTTP API，不接触 K8s。接口和设计细节见 [docs/design.md](docs/design.md)。

## 目录

| 路径 | 内容 |
|---|---|
| `ROADMAP.md` | 里程碑和每一步的完成标准 |
| `api/v1alpha1/` | `Sandbox`、`SandboxPool` 的字段定义 |
| `cmd/main.go` | 控制器程序的入口（位置由 kubebuilder 规定） |
| `cmd/nestbox-api/`、`cmd/nestbox-runtime/`、`cmd/nestbox-mcp/` | 另外三个程序的入口 |
| `internal/controller/` | Sandbox 和 SandboxPool 控制器 |
| `internal/apiserver/` | nestbox-api：对外的 HTTP 接口 |
| `internal/sandboxruntime/` | nestbox-runtime：在沙箱里执行命令 |
| `internal/autoscaler/`、`internal/mcpserver/` | 扩缩容、MCP 接入，目前只有说明 |
| `internal/httpserver/` | 几个 HTTP 程序共用的启动、关闭和错误格式 |
| `config/` | 部署清单，其中 CRD 和 RBAC 由 `make manifests` 生成，不要手改 |
| `docs/design.md` | 设计草案 |
| `docs/modules.md` | 每个模块的详细设计 |
| `docs/journal.md` | 开发日志：踩坑、数据、想法 |
| `hack/setup-ubuntu.sh` | 在 Ubuntu 服务器上安装开发工具 |
| `hack/check-env.sh` | Linux 环境检查 |
| `hack/check-env.cmd` | Windows 环境检查，仅本地开发时使用 |
| `hack/kind.yaml` | 本地集群配置 |
| `CLAUDE.md` | 给 Claude Code 的协作约定 |

常用命令（在 Linux 上运行）：`make build` 编译，`make test` 测试，`make lint` 检查代码规范。改了 `api/` 下的字段后，要运行 `make manifests generate`。

## 参考

设计参考了 [OpenKruise Agents](https://github.com/openkruise/agents)（OpenKruise 社区，Apache-2.0）。本项目是独立实现的精简版，与该社区没有隶属关系。

## 许可证

[Apache License 2.0](LICENSE)
