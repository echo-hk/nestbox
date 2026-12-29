# 路线图

一次只做一个里程碑，达到"完成标准"再进入下一个。

## 0. 环境

开发机：阿里云 ECS，4 核 8GB，按量付费，Ubuntu 24.04。

- [ ] 安全组只放行 22 端口，来源限制为自己的 IP；用密钥登录，不用密码
- [ ] 把项目推到 GitHub，在 ECS 上 `git clone`
- [ ] `bash hack/setup-ubuntu.sh`，完成后重新登录
- [ ] `bash hack/check-env.sh`
- [ ] `kind create cluster --config hack/kind.yaml`

**完成标准**：`check-env.sh` 没有 `MISSING`，`kubectl get nodes` 显示 1 个 `Ready`。

**8GB 内存怎么用**：集群约 2GB，编译高峰约 2–3GB，剩下的留给沙箱。平时预热池不超过 5 个，每个沙箱限制 128MB。以上是估算，实测后修正。

**停机**：每次用完先 `git push`，再选"节省停机模式"。开机后公网 IP 会变，安全组和 SSH 配置要跟着改。

## 1. Sandbox 控制器

创建一个 `Sandbox` 对象，自动起一个 Pod；删除对象，Pod 跟着消失。

骨架已经用下面的命令生成，**不用再执行**，留作记录：

```bash
kubebuilder init --domain echo-hk.github.io --repo github.com/echo-hk/nestbox
kubebuilder create api --group nestbox --version v1alpha1 --kind Sandbox --resource --controller
kubebuilder create api --group nestbox --version v1alpha1 --kind SandboxPool --resource --controller
```

- [ ] 定义 `Sandbox` 的 spec 和 status
- [ ] Reconcile：没有 Pod 就创建，状态同步回 `status.phase`
- [ ] 用 OwnerReference 实现级联删除
- [ ] 单元测试

**完成标准**：手动删掉 Pod 后，控制器的行为符合设计，并且有测试覆盖。

**要能回答**：Reconcile 为什么必须能重复执行？informer 缓存过期会造成什么问题？

## 2. 预热池

- [ ] 新增 `SandboxPool`，始终维持 N 个空闲沙箱
- [ ] 沙箱被领走后自动补足
- [ ] 处理"已经发出创建请求，但缓存里还看不到"的重复创建问题

**完成标准**：把 N 从 2 改到 10 再改回 2，数量准确，不多建。

## 3. HTTP API

Agent 只通过这组接口使用沙箱，接口定义见 `docs/design.md`。

- [ ] 领取、查询、执行、续期、释放五个接口
- [ ] API key 鉴权，只能操作自己的沙箱
- [ ] 用 `resourceVersion` 乐观锁保证一个沙箱只被领走一次
- [ ] 领取时清空 OwnerReference，让预热池补新的
- [ ] 冲突时换一个沙箱重试
- [ ] 到期自动回收，续期接口延长到期时间

**完成标准**：关闭自动补足，100 个并发请求抢 50 个沙箱，恰好 50 个成功；打开自动补足再测一遍，没有任何沙箱被领走两次。另外，用一个真实的 Agent 走通：领取 → 执行 Python → 释放。

**要能回答**：为什么不用 Redis 分布式锁？多副本部署时是否仍然正确？

## 4. gVisor 隔离和压测

- [ ] 通过 `runtimeClassName` 接入 gVisor
- [ ] 限制 CPU、内存和出网
- [ ] 正式压测前，把 ECS 临时换成 8 核 16GB 的独享型规格，测完换回来
- [ ] 压测：预热领取与冷启动对比，runc 与 gVisor 对比，并发 1/10/50

**完成标准**：得到 P50/P99 数据，写明机器配置，能解释瓶颈在哪。

## 5. 预测式扩容

- [ ] 先实现基线：按空闲水位扩缩容
- [ ] 再实现按请求到达率提前扩容
- [ ] 在同样的突发流量下对比两种策略

**完成标准**：同时给出延迟和空闲成本的对比，包括效果不好的场景。
