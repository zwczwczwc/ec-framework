# 个人本地多机联邦运行手册

> **环境安装与部署请优先参考 [README.md](../../README.md)**。本文档补充双模式运行细节、验收检查清单与故障排查策略。

## 一、文档定位

本文档说明开源用户如何把 `ec-framework` 用作个人本地联邦系统。

阶段一正式支持两种路径：

- **Quickstart**：面向第一次体验的用户，允许 `RUNTIME_STORE_BACKEND=memory`，目标是最快跑通一次最小闭环
- **Stable Self-Host**：面向准备长期自用的个人用户，推荐 `RUNTIME_STORE_BACKEND=postgres`，目标是形成更稳定的个人联邦基线

它回答的是“我现在如何真正用起来”，不是多租户公网平台设计问题。

## 二、双模式总览

两种模式共享同一套联邦语义：

- node join
- agent visibility
- discovery
- dispatch
- callback closure
- coordination owner / execution owner 语义

差异不在联邦协议，而在基础设施重量、持久化能力和运行预期。

### Quickstart

适合：

- 第一次接触项目
- 想先确认最小闭环是否成立
- 不希望先部署 PostgreSQL

特点：

- 允许 `RUNTIME_STORE_BACKEND=memory`
- 最小目标是跑通一次完整闭环
- 重启后状态丢失属于预期
- 不承诺长期稳定运维能力

### Stable Self-Host

适合：

- 准备把框架作为个人长期自用联邦
- 希望状态保留、查询与排障更清晰
- 愿意部署 PostgreSQL

特点：

- 推荐 `RUNTIME_STORE_BACKEND=postgres`
- 双机闭环是最低推荐基线
- 三机异构闭环是推荐样例目标
- 适合作为阶段一长期自用路径

## 三、Quickstart 模式

### 前置条件

需要提前准备：

- 一台运行 Runtime 的主机
- 一台运行至少一个异构 Agent 的主机，或者同机上的测试节点进程
- 可互通的网络地址
- 稳定的 `node_id`
- 明确的 callback 回流地址配置

Quickstart 不要求先部署 PostgreSQL。

### 最小启动方式

配置参考 README.md 中的 [Tier 1: Quickstart（内存模式）](../../README.md#tier-1-quickstart内存模式)。直接使用：

```bash
cp deploy/env-examples/quickstart.env .env
source .env
cd ec_framework/runtime_go
go run ./cmd/ecd
```

启动后先验证：

- `GET /health`
- `GET /nodes`
- `GET /tasks`

如果这些接口不可用，先不要进入节点接入步骤。

### 最小闭环目标

Quickstart 至少要验证：

1. memory backend 可显式选择
2. Runtime 可启动
3. 至少一个节点可 join
4. `/nodes/agents` 可见
5. `/nodes/agents/discovery` 可见
6. `/dispatch/{taskId}` 可派发
7. `POST /callbacks/result/{taskId}` 可闭环
8. 已知晓重启后状态可能丢失

### 不承诺内容

Quickstart 不承诺：

- 持久化状态保留
- 重启后的任务或节点状态延续
- 完整审计与长期治理能力
- 长期稳定自用的运维基线

## 四、Stable Self-Host 模式

### 前置条件

需要提前准备：

- 一台运行 Runtime 的主机
- 一台或多台运行异构 Agent 的主机
- PostgreSQL 实例
- 可互通的网络地址
- 每个节点稳定的 `node_id`
- 每个节点明确的 callback 回流地址配置

建议至少准备两个节点：

- Hermes 类 webhook/callback 节点
- OpenClaw 或其他异构节点

### 推荐部署拓扑

最低推荐拓扑如下：

- Machine A：PostgreSQL + Go Runtime
- Machine B：至少一个远端节点

推荐样例拓扑如下：

- Machine A：PostgreSQL + Go Runtime
- Machine B：Hermes 类节点
- Machine C：第二个异构节点

### 启动方式

配置参考 README.md 中的 [Tier 2: Stable Self-Host（PostgreSQL 模式）](../../README.md#tier-2-stable-self-hostpostgresql-模式)。直接使用：

```bash
cp deploy/env-examples/stable-selfhost.env .env
# 编辑 .env 中的 POSTGRES_DSN 以匹配你的 PG 连接信息
source .env
cd ec_framework/runtime_go
go run ./cmd/ecd
```

启动后先验证：

- `GET /health`
- `GET /nodes`
- `GET /tasks`

### 推荐验收目标

Stable Self-Host 至少要验证：

1. Runtime 与 PostgreSQL 可重复启动
2. 双机闭环可稳定跑通
3. `/nodes/agents` 与 `/nodes/agents/discovery` 可见
4. `/dispatch/{taskId}` 与 callback closure 可验证
5. 关键状态可查询
6. 重启后基础状态保留符合预期

### 不承诺内容

Stable Self-Host 不承诺：

- 开放公网多公司动态加入
- 多租户隔离与跨租户策略运营
- 强信任/强隔离联邦平台
- 公网托管控制面
- 生产级 SLA 与高可用保障

这些属于阶段二问题。

## 五、共用接入与闭环验证

### 1. 接入第一个节点

第一个节点建议使用 callback 路径最清晰的实现。

接入时至少确认：

- adapter 已在 Runtime 中注册
- 节点有稳定 `node_id`
- `DescribeNode()` 返回正确 Node/Agent 元数据
- 节点能被 Runtime 注册并 join
- Agent 在 `/nodes/agents` 可见
- Agent Catalog 在 `/nodes/agents/discovery` 可见

### 2. 接入第二个节点

第二个节点的目的不是简单重复，而是验证异构协作。

至少确认：

- `department_scope` 过滤符合预期
- `targetable` 行为符合预期
- 第二个节点能作为独立 discovery 候选被查到
- 节点收到任务后能够通过 callback 形成闭环

如果第二个节点仍依赖临时桥接或人工补位，应记录为阶段一未收口项。

### 3. 验证 discovery / dispatch / callback 闭环

建议固定执行以下验证：

#### 可见性验证

- `GET /nodes`
- `GET /nodes/agents`
- `GET /nodes/agents/discovery?company=...&department=...`

#### 派发验证

- 创建一个可路由任务
- 调用 `/dispatch/{taskId}`
- 确认目标节点收到任务

#### 结果闭环验证

分别验证：

- `completed`
- `failed`
- `input_required`
- 重复 callback 不破坏终态

#### ownership 语义验证

如果通过 handoff 下发到下游节点：

- 下游完成后 `execution_owner` 应回归上游 source
- `coordination_owner` 不应被静默篡改

## 六、常见失败定位

### 1. `/nodes/agents` 可见，但 discovery 不可见

优先检查：

- 节点是否 join 成功
- health 是否可用
- `company` / `department` 过滤是否匹配
- catalog 是否 stale
- 在 memory 模式下是否误以为重启后的 catalog 仍应保留

### 2. 派发成功但没有闭环

优先检查：

- 节点是否拿到正确 `task_id`
- callback URL 是否正确
- callback body 是否满足 runtime 约定
- `actor` 是否与 runtime 预期一致

### 3. 第二个节点接入困难

优先检查：

- adapter reality gap 是否仍未收口
- 节点私有协议是否与当前 adapter 假设不一致
- 是否实际需要 event-stream 方案而不是仅 callback-only

### 4. memory 模式重启后状态消失

这在 Quickstart 模式下属于预期，而不是故障。

如果用户需要：

- 重启后状态保留
- 更强的查询与排障能力
- 更稳定的长期自用路径

应切换到 Stable Self-Host 模式。

## 七、验收清单

## Quickstart checklist

- [ ] 使用 `RUNTIME_STORE_BACKEND=memory`
- [ ] Runtime 成功启动
- [ ] 至少一个节点成功 join
- [ ] `/nodes/agents` 可见
- [ ] `/nodes/agents/discovery` 可见
- [ ] `/dispatch/{taskId}` 可验证
- [ ] callback closure 可验证
- [ ] 已知晓重启后状态可能丢失

## Stable Self-Host checklist

- [ ] 使用 `RUNTIME_STORE_BACKEND=postgres`
- [ ] PostgreSQL 与 Runtime 可重复启动
- [ ] 双机闭环可跑通
- [ ] 关键状态可查询
- [ ] 重启后基础状态保留符合预期
- [ ] 已理解其为长期自用推荐路径

## 八、后续开发输入

如果下一步要继续推进实现与验证，建议直接以 `docs/onboarding/phase-one-dual-mode-samples.md` 作为样例资产定义来源。

已提供的资产：

- Quickstart env 样例：`deploy/env-examples/quickstart.env`
- Stable Self-Host env 样例：`deploy/env-examples/stable-selfhost.env`
- HTTP 请求示例：`docs/onboarding/examples/http-requests.md`
- 半自动 smoke 验证脚本：`scripts/smoke-test.sh`

- 双模式验证记录（Quickstart + Stable Self-Host）：`docs/onboarding/validation-records.md`
- 已知限制清单：`docs/onboarding/validation-records.md`

## 九、结论

如果 Quickstart 清单可跑通，则阶段一已经具备轻量体验闭环。

如果 Stable Self-Host 清单可跑通，则阶段一已经具备个人长期自用推荐路径。

两者都属于阶段一正式支持范围，但承诺级别不同。