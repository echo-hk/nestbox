# 设计草案 v0

这是动手之前的草案。实现时发现不合适就改，并在 `journal.md` 里记下原因。

## 复现范围

对照 OpenKruise Agents（源码版本 `22186bd`）：

| 原版 | Nestbox | 处理 |
|---|---|---|
| `sandbox-manager` | `nestbox-api` | 复现，三层结构简化为两层，自己定义 HTTP 接口 |
| `Sandbox` 控制器 | 同名 | 复现创建、状态、超时回收；不做暂停、升级、复用 |
| `SandboxSet` 控制器 | `SandboxPool` 控制器 | 复现补足和缩容；不做滚动更新 |
| `PoolAutoscaler` | 扩缩容控制器 | 先复现按水位扩缩容，再做预测式 |
| `agent-runtime` | 无 | 先用 K8s 的 `pods/exec` 代替 |
| `sandbox-gateway` | 无 | 不做 |
| `SandboxClaim`、`Checkpoint` | 无 | 不做 |
| `TrafficPolicy` 等出网策略 | 无 | 不做专门的资源，用 K8s 自带的 NetworkPolicy 限制出网 |

## 资源

| 资源 | 含义 | 关键字段 |
|---|---|---|
| `Sandbox` | 一个沙箱，对应一个 Pod | `spec.template`、`spec.expiresAt`、`status.phase` |
| `SandboxPool` | 一个预热池 | `spec.replicas`，**只计算没被领走的沙箱** |

API 组：`nestbox.echo-hk.github.io/v1alpha1`

领取不单独建资源，先用标签和注解记录归属，够用就不加复杂度。

## 状态

```
Pending ──Pod 就绪──> Ready ──被领取──> Claimed ──释放/超时──> Terminating
   │
   └──启动失败/超时──> Failed
```

第一版用完就销毁，不复用。复用需要彻底清理文件和进程，出错会造成任务之间的数据泄露。

## 接入方式

Agent **只通过 HTTP API 使用 Nestbox**，不接触 K8s，也不需要集群权限。只有 `nestbox-api` 有权操作 K8s。

| 方法和路径 | 作用 | 成功返回 |
|---|---|---|
| `POST /v1/sandboxes` | 领取一个沙箱，参数：`pool`、`ttlSeconds` | 201，`id` 和 `expiresAt` |
| `GET /v1/sandboxes/{id}` | 查询状态 | 200 |
| `POST /v1/sandboxes/{id}/exec` | 在沙箱里执行命令，参数：`command`、`timeoutSeconds` | 200，`exitCode`、`stdout`、`stderr` |
| `POST /v1/sandboxes/{id}/renew` | 续期 | 200，新的 `expiresAt` |
| `DELETE /v1/sandboxes/{id}` | 释放，可以重复调用 | 204 |

约定：

- **鉴权**：请求头带 API key；每个 key 只能操作自己领取的沙箱，访问别人的一律返回 404。
- **没有空闲沙箱**：返回 503，并用 `Retry-After` 提示多久后重试。
- **重复领取**：第一版不保证幂等。客户端超时重试可能多占一个沙箱，靠到期回收兜底。
- **命令执行失败不算接口失败**：`exitCode` 非 0 时，HTTP 仍返回 200。

`exec` 分两步实现，接口不变：

1. 第一版由 `nestbox-api` 调用 K8s 的 `pods/exec`，沙箱里不用装任何东西。
2. 压测如果证明这里是瓶颈，再在沙箱里放一个小服务，由 `nestbox-api` 直接转发请求。

## 领取流程

1. 从本地缓存列出 `Ready` 的沙箱，从随机位置开始选
2. 在**同一次更新**里完成四件事，并带上读到的 `resourceVersion`：
   - 写入领取者
   - 写入到期时间 `spec.expiresAt`
   - 把标签改为已领取
   - 清空 OwnerReference
3. API Server 返回 409 说明被别人抢先，换一个重试
4. 成功后，沙箱脱离 `SandboxPool` 的管理，控制器补一个新的

**正确性依赖第 2 步**：同一个版本只有一次更新能成功，与 `nestbox-api` 有几个副本无关。随机起点只是为了减少冲突。

**为什么要清空 OwnerReference**：预热池是空闲沙箱的 Owner。不清空的话，池子仍然认为它归自己管，不会补新的；删除池子时，正在使用的沙箱也会被一起删掉。

## 到期回收

Sandbox 控制器每次对账时检查 `spec.expiresAt`：已到期就删除，没到期就在到期那一刻再检查一次。续期接口只修改这个字段。

无论是 Agent 崩溃、`nestbox-api` 重启，还是客户端忘了释放，最终都由这里兜底。

## 权限

- `nestbox-api`：读写 `Sandbox`，以及 `pods/exec`。后者等于能在 Pod 里执行任意命令，所以只授权沙箱所在的命名空间。
- 沙箱 Pod：不挂载 ServiceAccount 令牌，避免沙箱里的代码访问 K8s API。

## 暂不支持

- 暂停和恢复
- 内存快照
- 流量网关（沙箱里的网页服务不能从外部访问）
- 按租户的配额
- 文件上传和下载接口（先用 `exec` 代替）

## 待决定

- [ ] 领取请求怎样做到幂等？（两个副本同时收到重试时，只靠缓存查重不可靠）
- [ ] Pod 意外退出时，`Sandbox` 是重建 Pod 还是标记为 `Failed`？
- [ ] 池子空了，领取请求是排队等待还是直接冷启动？
- [ ] 沙箱最长能占用多久？
