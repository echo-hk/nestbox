# 路线图

一次只做一个里程碑，达到"完成标准"再进入下一个。

设计细节见 [docs/modules.md](docs/modules.md)，每个里程碑标注了对应的章节。`docs/design.md` 是早期草案，两者不一致时以 `modules.md` 为准。

**做到里程碑 4，最小闭环就跑通了；做到里程碑 5，就是一个完整、能讲的项目。**

## 0. 环境

开发机：阿里云 ECS，4 核 8GB，按量付费，Ubuntu 24.04。

- [ ] 安全组只放行 22 端口，来源限制为自己的 IP；用密钥登录，不用密码
- [ ] 把项目推到 GitHub，在 ECS 上 `git clone`
- [ ] `bash hack/setup-ubuntu.sh`，完成后重新登录
- [ ] `bash hack/check-env.sh`
- [ ] `kind create cluster --config hack/kind.yaml`

**完成标准**：`check-env.sh` 没有 `MISSING`，`kubectl get nodes` 显示 1 个 `Ready`。

**8GB 内存怎么用**：集群约 2GB，编译高峰约 2–3GB，剩下的留给沙箱。平时预热池不超过 5 个，每个沙箱的内存上限从 256MB 开始试。以上是估算，实测后修正。

**停机**：每次用完先 `git push`，再选"节省停机模式"。开机后公网 IP 会变，安全组和 SSH 配置要跟着改。

## 1. Sandbox 控制器

创建一个 `Sandbox` 对象，自动起一个 Pod；删除对象或租约到期，Pod 跟着消失。设计见 `modules.md` 第 2、3 节。

骨架已经用下面的命令生成，**不用再执行**，留作记录：

```bash
kubebuilder init --domain echo-hk.github.io --repo github.com/echo-hk/nestbox
kubebuilder create api --group nestbox --version v1alpha1 --kind Sandbox --resource --controller
kubebuilder create api --group nestbox --version v1alpha1 --kind SandboxPool --resource --controller
```

这一步还没有 runtime，沙箱镜像先用任意能常驻的公共镜像，里程碑 4 再换。

- [ ] 定义 `Sandbox` 的 spec 和 status，加上 CEL 校验规则，并测试"改成别人"和"清空"都会被拒绝
- [ ] Reconcile：没有 Pod 就创建，用 OwnerReference 实现级联删除，补上操作 Pod 的 RBAC
- [ ] 把计算 phase 写成没有副作用的函数，同步到 `status.phase`
- [ ] 启动超时和 `Failed`，并测试"Pod 刚创建、缓存里还看不到"时不会误判
- [ ] 租约到期自动回收

**完成标准**：手动删掉 Pod 后，控制器的行为符合设计；到期瞬间续期，不会误删。两者都有测试覆盖。

**要能回答**：Reconcile 为什么必须能重复执行？informer 缓存过期会造成什么问题？

## 2. 预热池

设计见 `modules.md` 第 4 节。

- [ ] 新增 `SandboxPool`，始终维持 N 个空闲沙箱
- [ ] 沙箱被领走后自动补足
- [ ] 处理"已经发出创建请求，但缓存里还看不到"的重复创建问题
- [ ] 缩容时带前置条件，不误删刚被领走的沙箱
- [ ] 限制同时创建的数量，连续失败时退避

**完成标准**：把 N 从 2 改到 10 再改回 2，数量准确，不多建；缩容和领取同时发生时，不误删刚领走的沙箱。

**要能回答**：为什么不直接用 Deployment 做预热池？

## 3. nestbox-api：领取和租约

Agent 只通过 HTTP 接口使用沙箱。这一步只做控制路径，执行命令放在里程碑 4。设计见 `modules.md` 第 5 节。

- [ ] API key 鉴权，只能操作自己的沙箱
- [ ] 领取、查询、续期、释放四个接口
- [ ] 用 `resourceVersion` 乐观锁保证一个沙箱只被领走一次
- [ ] 领取时清空 OwnerReference，让预热池补新的
- [ ] 冲突时重新读取：仍然空闲就重试同一个，已被领走就换下一个
- [ ] 用 `Idempotency-Key` 和 Lease 实现幂等领取
- [ ] 镜像、Deployment（2 个副本）、Service，以及只授权沙箱所在命名空间的 RBAC

**完成标准**：

- 关闭自动补足，100 个并发请求抢 50 个沙箱，恰好 50 个成功；打开自动补足再测一遍，没有任何沙箱被领走两次。用 envtest 测，不需要真的启动 50 个沙箱。
- 两个副本同时收到同一个幂等键，只领走一个。

**要能回答**：为什么不用 Redis 分布式锁？多副本部署时是否仍然正确？

## 4. nestbox-runtime：执行命令

沙箱里的小型 HTTP 服务，由 `nestbox-api` 转发请求。它不依赖 K8s，可以先在 Linux 上单独开发和测试。设计见 `modules.md` 第 5、6 节。

- [ ] 执行命令，一次性返回结果
- [ ] 改成 SSE 流式输出
- [ ] 超时、取消、进程组，用 `sleep 1000 &` 这类命令测试
- [ ] 短期令牌：`nestbox-api` 签发，runtime 校验
- [ ] `nestbox-api` 的执行接口：确认归属和租约，再转发
- [ ] 带 Python 和 runtime 的沙箱镜像，就绪探针指向 `/healthz`

可选，时间不够就不做：文件接口、会话、配额。

**完成标准**：用一个真实的 Agent 走通：领取 → 执行 Python → 释放。

**注意**：这时还没有 gVisor 和网络限制，只执行自己信任的代码。

**要能回答**：为什么不用 `pods/exec`？令牌里为什么要写沙箱 UID？

## 5. gVisor 隔离和压测

设计见 `modules.md` 第 7、10 节。

- [ ] 通过 `runtimeClassName` 接入 gVisor
- [ ] 限制 CPU、内存和临时存储，实测内存上限该设多少
- [ ] 用 NetworkPolicy 限制入站和出站，并用"应该连不上"的测试证明它真的生效
- [ ] 正式压测前，把 ECS 临时换成 8 核 16GB 的独享型规格，测完换回来
- [ ] 压测：预热领取与冷启动对比，runc 与 gVisor 对比，并发 1/10/50

**完成标准**：隔离测试通过；得到 P50/P99 数据，写明机器配置，能解释瓶颈在哪。

## 6. nestbox-mcp

把 HTTP API 包装成 MCP 工具，只做转换，不含业务逻辑。设计见 `modules.md` 第 8 节。

- [ ] 用官方 Go SDK 实现 stdio 方式的 MCP 服务
- [ ] 领取、执行命令、执行 Python、释放四个工具
- [ ] 命令失败时正常返回结果并标记 `isError`，过长的输出要截断
- [ ] 读写文件两个工具（依赖里程碑 4 的可选文件接口，没做就跳过）

**完成标准**：在一个 MCP 客户端里完成一次任务。

## 7. 预测式扩容

设计见 `modules.md` 第 9 节。

- [ ] `nestbox-api` 暴露领取请求计数，包含失败的请求
- [ ] 先实现基线：按空闲水位扩缩容
- [ ] 写离线模拟器，用请求时间序列调参数
- [ ] 再实现按请求到达率提前扩容
- [ ] 在同样的突发流量下对比两种策略

**完成标准**：同时给出延迟和空闲成本的对比，包括效果不好的场景。
