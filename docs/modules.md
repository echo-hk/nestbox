# 模块设计 v1

对应新版架构图。状态：**只有方案，没有实现，所有性能相关的数字都未测。**

和 `design.md`（v0）不一致的地方以本文为准，差异列在第 1 节。确认后再合并回 `design.md`。

## 0. 总览

### 程序和模块

| 程序 | 包含的模块 | 运行位置 | 权限 |
|---|---|---|---|
| `nestbox-controller` | Sandbox、SandboxPool、扩缩容三个控制器 | 集群内 `nestbox-system` | 读写 Sandbox、SandboxPool、Pod |
| `nestbox-api` | 鉴权、配额、领取、执行、文件 | 集群内 `nestbox-system` | 读写 Sandbox、Lease，**没有 Pod 权限** |
| `nestbox-runtime` | 执行、流式输出、文件、会话 | 每个沙箱 Pod 内 | 没有任何 K8s 权限 |
| `nestbox-mcp` | MCP 接入 | Agent 所在的机器 | 只有用户自己的 API key |

三个控制器放在同一个程序里：共用一份缓存，部署简单，也省内存。

### 两条路径

- **控制路径**（领取、续期、释放）：`nestbox-api` → K8s API Server → 控制器。要求正确，频率低。
- **数据路径**（执行、文件）：`nestbox-api` → `nestbox-runtime`，直连 Pod IP，不经过 API Server。要求快，数据量大。

分开的原因：API Server 和 etcd 是整个集群共用的，不应该承担命令输出这类流量。

### 信任边界

**沙箱 Pod 里的一切都不可信，包括 `nestbox-runtime`。** 用户代码和它在同一个容器里，要假设它可能被攻破。后面很多设计都由此而来：沙箱里不放任何秘密，`nestbox-api` 也不信任它的返回。

### 一次完整调用

1. Agent 请求领取，`nestbox-api` 鉴权、查配额，用乐观锁改一个空闲 Sandbox。
2. SandboxPool 控制器发现空闲数少了一个，补建。
3. Agent 请求执行，`nestbox-api` 确认归属和租约，签发短期令牌，转发给 Pod 里的 runtime。
4. runtime 启动进程，边运行边把输出流式传回。
5. Agent 释放，或租约到期，Sandbox 控制器删除 Sandbox，Pod 级联删除。

## 1. 和 design.md v0 的差异

| 主题 | v0 | v1 | 原因 |
|---|---|---|---|
| 执行 | 先用 `pods/exec` | 直接做 `nestbox-runtime` | `pods/exec` 断开后进程可能仍在运行，超时和取消不好控制；权限也过大 |
| 409 的含义 | 被别人抢先 | **不一定**，要重新读取再判断 | 控制器更新 `status` 也会改变 `resourceVersion` |
| 归属信息 | 标签和注解 | 写入 `spec.claim`，标签只用于查询 | 字段有类型，可以加校验规则 |
| 幂等领取 | 不保证 | 支持 `Idempotency-Key` | 新架构图的要求 |
| 配额、文件、MCP | 不做 | 做 | 新架构图的要求 |

## 2. 资源定义（CRD）

类比 Spring：CRD 相当于实体类加表结构，`spec` 是用户想要的，`status` 是系统观察到的。

### Sandbox

| 字段 | 谁来写 | 含义 |
|---|---|---|
| `spec.template` | 创建者 | 镜像、资源限制、`runtimeClassName`。只开放少量字段，不直接暴露整个 PodSpec |
| `spec.claim` | nestbox-api | `owner`、`requestHash`、`claimedAt`。为空表示没被领走 |
| `spec.expiresAt` | nestbox-api | 租约到期时间，绝对时间 |
| `status.phase` | Sandbox 控制器 | 只用于展示和筛选 |
| `status.podUID`、`status.podIP` | Sandbox 控制器 | 对应的 Pod。只在从缓存里看到 Pod 之后才写，原因见第 3 节 |
| `status.conditions` | Sandbox 控制器 | 失败原因等细节 |

标签：`pool`、`claimed`、`owner`、`request-hash`，只为了能按条件查询。它们和 `spec.claim` 在同一次更新里写入，所以不会不一致。

**校验规则（CEL，写在 CRD 里）**：

- `spec.template` 创建后不能改。
- `spec.claim` 写入后不能改也不能清空。这是防止重复领取的第二道保险：即使代码有 bug，API Server 也会拒绝。

**`spec.claim` 的规则要写在 `spec` 这一层，不能写在 `claim` 字段上。** 引用了 `oldSelf` 的规则，只有新旧对象里都有这个字段时才会执行。`claim` 是可选字段，一旦被清空，写在它上面的规则就直接跳过。用 envtest（K8s 1.37）实测的结果：

| 操作 | 规则写在 `claim` 上 | 规则写在 `spec` 上 |
|---|---|---|
| 第一次写入 | 允许 | 允许 |
| 改成别人 | 拒绝 | 拒绝 |
| 清空 | **允许，漏了** | 拒绝 |

`spec.template` 设为必填就没有这个问题，因为它不可能被清空。

### SandboxPool

| 字段 | 含义 |
|---|---|
| `spec.replicas` | 期望的空闲沙箱数，**包含正在启动的，不包含被领走的** |
| `spec.template` | 沙箱模板 |
| `spec.autoscaling` | 可选：`min`、`max`、策略。设置后 `replicas` 由扩缩容控制器管理 |
| `status.ready`、`status.pending` | 可领取的数量、正在启动的数量 |

### 状态机

| phase | 判断条件（从上往下，先匹配先算） |
|---|---|
| `Terminating` | 有 `deletionTimestamp` |
| `Failed` | Pod 失败、消失，或启动超时 |
| `Claimed` | Pod 就绪，且 `spec.claim` 不为空 |
| `Ready` | Pod 就绪，且 `spec.claim` 为空 |
| `Pending` | 其他情况 |

phase 每次都**从事实重新计算**，不要写成"从上一个状态跳到下一个状态"。这样控制器漏掉事件或重启后，结果仍然正确。

**判断能不能领，要看 `spec.claim`，不能只看 phase。** `spec` 和 `status` 分两次写，中间会有一小段时间"已被领走，但 phase 还是 Ready"。

## 3. Sandbox 控制器

**职责**：一个 Sandbox 对应一个 Pod；同步状态；到期回收。

类比 Spring：像一个会被反复触发的幂等任务，每次都重新对比"应该是什么样"和"现在是什么样"。

### 对账步骤

1. 读取 Sandbox，不存在就结束。
2. 正在删除就结束。Pod 由 OwnerReference 级联删除，第一版不需要 finalizer。
3. 租约到期就删除 Sandbox，然后结束。
4. 查找同名 Pod：
   - 没有 Pod，且 `status.podUID` 为空：从未创建过，创建。
   - 没有 Pod，但 `status.podUID` 有值：曾经有过，标记 `Failed`，不重建。
5. 重新计算 phase，有变化才写 `status`。`podUID` 取自缓存里读到的 Pod，不取自创建请求的返回值。
6. 算出下一次需要检查的时间（租约到期、启动超时，取较早的），用 `RequeueAfter` 定时。

### 关键设计

- **Pod 名等于 Sandbox 名**。缓存有延迟时重复创建会得到 `AlreadyExists`，当作成功处理，不会多建。
- **Pod 丢了不重建**。里面的文件和进程已经没了，悄悄换一个新的会让 Agent 以为状态还在。空闲的 `Failed` 沙箱由池子替换；已领走的保留到租约到期，让用户能看到原因。
- **`status.podUID` 要等缓存里看到 Pod 之后才写**。Sandbox 和 Pod 是两份独立的缓存，更新有先后。如果创建 Pod 后立刻把返回的 UID 写进 `status`，下一次对账可能读到新的 Sandbox（`podUID` 有值），却读不到刚创建的 Pod，于是误判为"曾经有过，丢了"，标记 `Failed`，池子再把这个好沙箱删掉。等看到了再写，"`podUID` 有值但没有 Pod"才真的表示 Pod 丢了。代价是 Pod 如果在被看到之前就消失，会重建一个；这时沙箱还没就绪，不可能被领走，所以是安全的。（由推理得出，尚未用测试复现。）
- **到期删除要带前置条件**（`Preconditions` 里的 UID 和 `resourceVersion`）。否则会出现：用户刚续期，控制器的缓存还是旧的，把沙箱删了。带上条件后，API Server 返回 409，重新对账即可。
- **定时器不怕重启**。到期时间存在对象里，控制器重启后会重新遍历所有对象，定时自动恢复。

### 任务拆分

1. 定义字段和校验规则，生成 CRD，手动创建一个 Sandbox 看看。测试 `spec.claim` 的三种操作：第一次写入、改成别人、清空。
2. 只做创建 Pod，设置 OwnerReference。
3. 把"计算 phase"写成一个没有副作用的函数，先写单元测试。
4. 加上启动超时和 `Failed`。测试缓存延迟：Pod 刚创建，紧接着的下一次对账读取 Pod 返回 NotFound，这时不能标记 `Failed`。可以用 controller-runtime 的 `interceptor` 模拟。
5. 加上租约回收，测试"到期瞬间续期"。

**要能回答**：为什么 Reconcile 只收到名字，而不是事件内容？为什么 Pod 创建成功了，紧接着却可能读不到它？

## 4. SandboxPool 控制器

**职责**：让没被领走的沙箱数量等于 `spec.replicas`。

### 对账步骤

1. 按标签列出本池中**没被领走、没在删除**的沙箱。
2. 删除其中 `Failed` 的。
3. `差值 = replicas - (Ready 数 + Pending 数)`。
4. 差值大于 0 就补建；小于 0 就删除，先删 `Pending`，再删最新的 `Ready`。
5. 更新 `status`。

### 关键设计

- **重复创建问题**。刚创建的对象可能还没进缓存，下一次对账会以为没建，于是多建。做法参考 ReplicaSet 的 expectations：在内存里记下"我刚创建了哪些"，缓存里看到之前不再补建，并设置超时。控制器重启时缓存会重新完整加载，所以这份记录可以丢。
- **为什么不能像 Pod 那样用固定名字防重复**：沙箱被领走后会离开池子，但名字还占着，编号会越来越乱。
- **缩容不能误删刚被领走的沙箱**。删除时同样带 `resourceVersion` 前置条件；返回 409 就跳过，重新对账。**这是最容易漏掉的并发问题。**
- **限制同时创建的数量**，默认 2。4 核机器上一次启动太多，每个都会变慢。
- **连续失败要退避**。镜像名写错时，否则会无限地创建、失败、删除。

### 任务拆分

1. 先写会多建的朴素版本，用测试把问题复现出来，记进 `journal.md`。
2. 加上 expectations，同一个测试通过。
3. 加上缩容和前置条件，测试"缩容和领取同时发生"。

**要能回答**：为什么不直接用 Deployment 做预热池？（提示：改标签确实能把一个 Pod 从 ReplicaSet 里拿走，它也会补一个新的。但拿走之后，租约、状态和到期回收由谁管？缩容和领取同时发生时，怎么保证不误删？）

## 5. nestbox-api

**职责**：Agent 的唯一入口。无状态，可以跑多个副本。

### 接口

| 方法和路径 | 作用 | 成功 |
|---|---|---|
| `POST /v1/sandboxes` | 领取：`pool`、`ttlSeconds`，可选请求头 `Idempotency-Key` | 201；重复请求返回 200 和同一个沙箱 |
| `GET /v1/sandboxes/{id}` | 查询 | 200 |
| `POST /v1/sandboxes/{id}/renew` | 续期 | 200 |
| `DELETE /v1/sandboxes/{id}` | 释放，可重复调用 | 204 |
| `POST /v1/sandboxes/{id}/exec` | 执行命令，返回 SSE 流 | 200 |
| `PUT`、`GET /v1/sandboxes/{id}/files?path=` | 上传、下载文件 | 204、200 |
| `POST /v1/sandboxes/{id}/sessions` | 创建会话 | 201 |

| 错误 | 状态码 |
|---|---|
| API key 无效 | 401 |
| 沙箱不存在，或属于别人 | 404（不透露它是否存在） |
| 同一个幂等键正在处理 | 409 + `Retry-After` |
| 租约已到期 | 410 |
| 超出配额 | 429 |
| 没有空闲沙箱 | 503 + `Retry-After` |

### 鉴权

- key 是随机生成的长字符串，服务端只存 SHA-256 哈希，放在 K8s Secret 里。它本身足够随机，不需要 bcrypt 这类慢哈希。
- 类比 Spring：写成一个中间件，相当于 `OncePerRequestFilter`，把 `owner` 放进请求的 context。
- 每个带 `{id}` 的接口都要检查 `spec.claim.owner`。这个检查集中写在一处，避免新增接口时漏掉。

### 领取

1. 从缓存里选出候选：phase 为 `Ready`、`spec.claim` 为空、不在删除中、有 Pod IP。
2. 从随机位置开始尝试。
3. **一次更新**完成四件事，并带上 `resourceVersion`：写 `spec.claim`、写 `spec.expiresAt`、改标签、去掉 OwnerReference。
4. 返回 409 时，直接向 API Server 重新读取：仍然空闲就重试同一个，已被领走就换下一个。
5. 候选用完后，向 API Server（不经缓存）再查一次，确认真的没有才返回 503。

第 4、5 步缺一不可。省略的话，沙箱明明还有，也可能返回 503，"恰好 50 个成功"会变成 49 个。

类比 Spring：`resourceVersion` 相当于 JPA 的 `@Version`，409 相当于 `OptimisticLockException`。注意：用 Patch 时默认**不带**版本检查，要显式打开。

### 幂等

**问题**：客户端超时重试时，两个副本可能同时处理同一个 `Idempotency-Key`。各自查缓存都查不到，于是领走两个。

**做法**：用 K8s 自带的 `Lease` 对象当这个键的短期互斥锁。同名对象只能创建成功一次。

1. `requestHash = hash(owner + key)`。按标签直接查 API Server，已有对应沙箱就返回它。
2. 创建名为 `claim-<requestHash>` 的 Lease。已存在且没过期，返回 409；已过期，带版本检查接管。
3. 拿到锁后**再查一次**，防止别人在第 1、2 步之间刚好完成。
4. 正常领取，`requestHash` 在同一次更新里写入。
5. 删除 Lease。

**已知边界**：如果持锁的副本卡住的时间超过了锁的有效期，仍可能领走两个。所以整个领取过程限时 5 秒，锁有效期 15 秒。最坏的结果只是多占一个沙箱，到期会回收；**不会**造成一个沙箱被两人使用，那由 `resourceVersion` 保证。

没带 `Idempotency-Key` 的请求跳过以上步骤，不多花时间。

### 配额

每个 key 限制同时持有的沙箱数。第一版做**软限制**：领取前数一下当前持有几个。并发请求可能略微超出，文档里要写明。严格限制需要给每个用户一个带版本的计数对象，会增加领取延迟，暂时不做。

### 转发到 runtime

- **令牌**：`nestbox-api` 用 Ed25519 私钥签发有效期 60 秒的令牌，写明目标沙箱的 UID 和允许的操作。runtime 只持有**公钥**，所以沙箱里没有可偷的秘密，也无法伪造请求去访问别的沙箱。
- **为什么要写沙箱 UID**：Pod 删除后 IP 会分给别的 Pod。缓存稍旧，请求就可能发到别人的沙箱。runtime 发现 UID 不是自己就拒绝。
- **不信任返回**：禁止跟随重定向（否则被攻破的沙箱可以让 `nestbox-api` 去访问内网），限制响应大小，设置超时。
- **执行时长**不能超过租约剩余时间。

### SSE 流式输出

| 事件 | 内容 |
|---|---|
| `started` | `execId` |
| `stdout`、`stderr` | 一段输出 |
| `exit` | `exitCode`、`durationMs`、`timedOut`、`truncated` |
| `error` | 系统错误，和命令本身失败区分开 |

选 SSE 而不是 WebSocket：输出是单向的，SSE 就是普通 HTTP，好调试。以后要做交互式终端时再考虑 WebSocket。

要注意：每段输出后立即 flush；流式接口不能设写超时；定时发心跳；中文字符可能被切在两段之间，要拼完整再发。

**客户端断开时**：默认终止进程，避免没人要的任务占着 CPU。

## 6. nestbox-runtime

**职责**：沙箱里的小型 HTTP 服务，负责启动和管控用户进程。静态编译的 Go 程序，不依赖镜像里的任何东西。

### 接口

`GET /healthz`、`POST /v1/exec`、`PUT`/`GET /v1/files`、`POST`/`DELETE /v1/sessions/{id}`。除 `/healthz` 外都要验证令牌。

Pod 的就绪探针指向 `/healthz`，所以 `Ready` 就表示"已经能执行命令"，而不只是"容器启动了"。

### 进程管控

| 问题 | 做法 |
|---|---|
| 命令会再启动子进程，只杀父进程杀不干净 | 每次执行放进独立的进程组，终止时杀整个组 |
| 超时 | 先发 SIGTERM，等 2 秒，再发 SIGKILL |
| 孤儿进程变成僵尸 | 用 `tini` 作为 1 号进程。不要自己回收所有子进程，会和 Go 的 `cmd.Wait` 冲突 |
| 输出太多或客户端太慢 | 使用固定大小的缓冲；单次输出上限 10 MB，超出就截断并标记 |
| 子进程一直占着输出管道，导致请求不结束 | 主进程退出后，最多再等 1 秒就关闭管道 |

### 和用户代码隔开

runtime 用 root 运行，用户代码用普通用户（UID 1000）运行，这样用户代码不能直接杀掉或调试 runtime。容器只保留切换用户和发信号所需的三个权限：`SETUID`、`SETGID`、`KILL`。这里的 root 仍在 gVisor 里面，不是宿主机的 root。

这是为了减少误伤和低成本攻击，**不是安全边界**。真正的边界是 gVisor 和 `nestbox-api` 的校验。

### 文件

- 只允许访问 `/workspace`，用 Go 的 `os.Root` 防止 `../` 和符号链接逃出目录。
- 由一个以 UID 1000 运行的子进程读写（runtime 用另一个参数启动自己即可）。原因有两个：去掉多余权限后，root 也不能随意读写别人的目录；而且用 root 写入的文件，用户代码改不了。
- 先写临时文件再改名，避免读到一半的内容。单个文件上限 100 MB。

### 会话

| 版本 | 能力 | 做法 |
|---|---|---|
| 第一版 | 保留当前目录和环境变量 | runtime 记录这两项，每次仍启动新进程 |
| 第二版 | 保留 Python 变量 | 常驻一个 Python 进程，用单独的管道传代码和结束标记，不和用户输出混在一起 |

第二版对 Agent 更有用，但要处理死循环、崩溃和取消，等第一版稳定后再做。

### 任务拆分

runtime 完全不依赖 K8s，可以在 Linux 上单独开发和测试：

1. 执行命令，一次性返回结果。
2. 改成流式。
3. 超时、取消、进程组。用 `sleep 1000 &` 这类命令测试。
4. 令牌校验。
5. 文件，然后是会话。

## 7. 沙箱 Pod

| 配置 | 值 | 原因 |
|---|---|---|
| `runtimeClassName` | `gvisor` | 用户代码不直接接触宿主机内核 |
| `restartPolicy` | `Never` | 自动重启会悄悄丢掉状态 |
| `automountServiceAccountToken` | `false` | 沙箱里没有 K8s 凭证 |
| `enableServiceLinks` | `false` | 不把集群里的服务地址写进环境变量 |
| `allowPrivilegeEscalation` | `false` | 禁止通过 setuid 程序提权 |
| 根文件系统 | 只读，另挂 `/workspace` 和 `/tmp` 并限制大小 | 防止写满节点磁盘 |
| CPU、内存、临时存储 | 都设上限 | 防止影响其他沙箱 |

**内存**：128 MB 可能不够。gVisor 自身也占用这份额度；而且从用户报告看，超限时被杀的是**整个沙箱**，不只是出错的进程。建议从 256 MB 开始实测。进程数限制在 gVisor 下的表现也和 runc 不同，要实测。

**runtime 怎么放进去**：第一版直接打进沙箱镜像。以后要支持任意镜像时，再用 init container 拷贝进去。

### 网络

- **入站**：只允许 `nestbox-api` 访问 runtime 端口。沙箱之间互相不能访问。
- **出站**：第一版全部禁止。以后按池子开放外网时，仍要排除内网地址和云服务器元数据地址。阿里云的元数据地址是 `100.100.100.200`，在 `100.64.0.0/10` 网段里。
- **必须先验证 NetworkPolicy 真的生效**。kindnet 文档说支持，但也有较早的资料说 kind 默认不执行。策略不生效时不会报错，所以要写一个"应该连不上"的测试。

## 8. nestbox-mcp

**职责**：把 HTTP API 包装成 MCP 工具，让支持 MCP 的 Agent 直接使用。只做转换，不含业务逻辑。

### 工具

| 工具 | 参数 |
|---|---|
| `create_sandbox` | `ttl_seconds` |
| `run_command` | `sandbox_id`、`command`、`timeout_seconds` |
| `run_python` | `sandbox_id`、`code` |
| `read_file`、`write_file` | `sandbox_id`、`path`、`content` |
| `release_sandbox` | `sandbox_id` |

### 关键设计

- **`sandbox_id` 由模型显式传入**，不要绑定到 MCP 会话。MCP 2026-07-28 版规范取消了协议层的会话和 `Mcp-Session-Id`，跨调用的状态要由服务端生成标识，作为普通参数传递。
- **第一版只做 stdio**：程序运行在 Agent 所在的机器上，API key 从环境变量读取，通过 SSH 隧道访问 `nestbox-api`。这样不用开放公网端口，也不用设计远程鉴权。
- **命令失败不是协议错误**。退出码非 0 时正常返回结果并标记 `isError`，让模型看到错误信息后自己修正。
- **输出要截断**：保留开头和结尾，并说明省略了多少，避免占满模型的上下文。
- 使用官方 Go SDK（v1.7.0 起支持 2026-07-28 规范）。

模型很可能忘记调用 `release_sandbox`，所以默认租约要短，由到期回收兜底。

## 9. 扩缩容控制器

**职责**：只修改 `SandboxPool.spec.replicas`，不直接创建沙箱。补建仍由 SandboxPool 控制器负责。

### 架构图缺少的一条线

预测需要知道**请求来得多快**，图里没有这个数据的来源。做法：`nestbox-api` 暴露计数器 `nestbox_claim_requests_total`，扩缩容控制器每 5 秒读取一次所有副本并求和。

- **必须包含失败的请求**。只统计成功领取的话，池子空了以后数字反而下降，会在最缺的时候缩容。
- 副本重启后计数器归零，数值变小时要按"从 0 开始"处理。
- 第一版直接读取，不依赖 Prometheus，省内存。

### 两种策略

**基线（按水位）**：可领取的比例低于下限就增加，高于上限并持续一段时间才减少。

**预测**：一个沙箱被领走后，要过启动时间 `L` 才能补上，所以空闲数要覆盖 `L` 这段时间里到达的请求：

```
target = ceil(λ·L + z·sqrt(λ·L))      再限制在 [min, max] 之间
```

- `λ`：预测的到达率，用指数加权平均加上趋势项估计。
- `L`：最近实测启动时间的 P90，不要写死。
- `z`：安全系数，1.65 大约对应 95% 的请求不用等（假设请求到达符合泊松分布）。

例：每秒 2 个请求，启动要 3 秒，平均需要 6 个，加上余量是 11 个。

这就是库存管理里的"安全库存"：提前期是启动时间，需求是领取请求。

### 关键设计

- **扩容立即执行，缩容要慢**：取过去 5 分钟里最大的目标值，防止来回抖动。
- **`max` 不能超过机器承受能力**。4 核上同时启动太多，`L` 会变大，公式又会要求更多，形成恶性循环。
- **先写离线模拟器**：输入一段请求时间序列，输出等待比例和空闲成本。调参数不用真的启动沙箱，也能覆盖更多流量形态。
- 突然爆发、之前毫无征兆的流量，预测也没用。要如实写进结论。

## 10. 指标、压测、部署

架构图没画，但没有它们就拿不出数据。

**指标**：领取延迟和结果、409 冲突次数、池子可领取数、沙箱启动耗时、首个输出字节的延迟、到期回收数。

**压测工具**：按**固定到达率**发请求，而不是"上一个返回再发下一个"。后者在系统变慢时会自动降低压力，测出的 P99 偏好看。

**并发正确性测试不需要真的启动 50 个沙箱**。用 envtest（只有 API Server 和 etcd），直接创建 50 个标记为 `Ready` 的 Sandbox 对象，再并发领取。更快，也不受 8 GB 内存限制。

**部署**：Kustomize 清单；控制器开启选主；`nestbox-api` 跑 2 个副本，用来验证多副本下仍然正确。

## 11. 里程碑调整

已合并到 [ROADMAP.md](../ROADMAP.md)，任务和进度以那里为准，这里只保留概览。新架构比原路线图多了 runtime、MCP、配额、幂等、文件和会话，所以这样排：

| 里程碑 | 内容 | 完成标准 |
|---|---|---|
| 0 | 环境 | 不变 |
| 1 | Sandbox 控制器（含租约回收） | 到期瞬间续期，不会误删 |
| 2 | SandboxPool 控制器 | 2 → 10 → 2 不多建；缩容不误删刚领走的 |
| 3 | nestbox-api：鉴权、领取、幂等、续期、释放 | 100 抢 50 恰好 50 个；两个副本同时收到同一个幂等键，只领走一个 |
| 4 | nestbox-runtime：执行、流式、超时、令牌 | 真实 Agent 走通"领取 → 执行 Python → 释放" |
| 5 | gVisor、网络限制、压测 | 隔离测试通过，得到 P50/P99 |
| 6 | nestbox-mcp | 在一个 MCP 客户端里完成一次任务 |
| 7 | 预测式扩容 | 和基线对比延迟与空闲成本，包括效果不好的场景 |

**做到里程碑 5 就是一个完整、能讲的项目。** 文件、会话、配额是可选项，放在里程碑 4 之后，时间不够就不做。

## 12. 待决定

- [ ] 池子空了：第一版直接返回 503，是否需要冷启动？（建议先不做）
- [ ] 租约：默认 10 分钟、单次最长 30 分钟、总时长最长 2 小时，是否合适？
- [ ] 沙箱要不要能访问外网？（建议默认禁止；需要 `pip install` 时，在镜像里预装常用库）
- [ ] 会话是否需要做到保留 Python 变量？

## 参考

- [OpenKruise Agents](https://github.com/openkruise/agents)、[kubernetes-sigs/agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox)
- [MCP 2026-07-28 变更说明](https://modelcontextprotocol.io/specification/2026-07-28/changelog)、[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [kindnet 网络策略](https://kindnet.sigs.k8s.io/docs/user/network-policies/)
- gVisor 的内存和进程数行为来自用户报告，不是官方文档，需要实测：[内存](https://github.com/akernel-dev/gvisor/pull/30)、[进程数](https://github.com/aerol-ai/microvm/pull/862)
