# ec-framework 生产优化路线图

## 一、文档定位

本文档给出当前 `ec-framework` 的生产优化路线图，目标不是继续扩张功能范围，而是回答以下问题：

1. 当前系统距离“真实可用的生产环境”还差什么。
2. 哪些事情必须优先完成，哪些事情可以延后。
3. 当前系统适合什么部署边界，不适合什么部署边界。
4. Runtime、Adapter、Discovery、治理与文档体系下一阶段应该如何收口。

本文档不替代 `docs/design/` 的产品架构设计文档，也不替代 `docs/plans/` 的阶段实施记录。它的职责是把“当前已经有什么”和“下一步最值得做什么”收敛成一份面向生产化的优先级清单。

## 二、当前总体判断

当前 `ec-framework` 已经不是单纯的概念验证系统。

它已经具备：

- 统一的 Entry → Runtime → Adapter 协作骨架
- 任务生命周期、交接链路、健康状态、治理记录、审计记录
- 基于 Node 的注册与发现
- 基于 Agent Catalog 的候选发现与显式定向能力
- `coordination_owner` / `execution_owner` 分离语义
- callback 驱动的结果闭环
- PostgreSQL 持久化基础能力

因此，它已经具备**受控环境下的内部试点可用性**。

但它还不应被表述为：

- 面向开放多公司联邦的成熟生产系统
- 已完成大规模动态接入治理的平台
- 已完成强安全、强 SLA、强运维隔离的多租户控制面

## 三、当前推荐部署边界

### 3.1 当前推荐支持的边界

当前系统适合优先支持以下部署边界：

- 单公司、受控多节点联邦
- 节点清单可控、接入方可控的内部环境
- callback 为主的任务结果闭环
- 以人工治理和显式配置为主的接入模式
- 对阶段一开源用户，同时正式支持两种路径：
  - Quickstart：允许使用 memory backend 的轻量体验路径
  - Stable Self-Host：推荐使用 PostgreSQL 的长期自用路径

### 3.2 当前不建议承诺的边界

当前不应默认承诺以下能力：

- 开放式多公司动态加入
- 高规模跨组织信任联邦
- 强一致分布式事件回放与补偿
- 复杂多租户隔离与跨租户策略运营
- 所有异构节点都可零改造自动接入

## 四、路线图总览

后续工作建议按三层优先级推进：

- **P0：生产基线收口** — 决定系统是否能在受控环境中稳定使用
- **P1：扩展性与治理能力收口** — 决定系统是否能从内部试点走向更广泛部署
- **P2：联邦平台化演进** — 决定系统是否能演进为更开放的多组织联邦平台

---

## 五、P0：生产基线收口

### P0-1 修复真实 Adapter 接入差距

#### 目标

把当前“文档和代码上支持异构节点”收口为“至少两类真实接入模式都可稳定工作”。

#### 当前主要问题

当前最明显的现实差距不在 Runtime Core，而在 Adapter Reality Gap：

- Hermes 路径已经相对清晰
- OpenClaw 当前 gateway 模式与现有 REST adapter 不一致
- 某些新 adapter 仍处于 stub 或 callback-only 参考阶段

#### 建议动作

- 明确 OpenClaw 的正式接入协议路径：
  - WebSocket adapter，或
  - 确认可切换到 REST 模式
- 固化至少一个 webhook/callback 型参考接入
- 固化至少一个 event-stream / WebSocket 型参考接入
- 更新接入指引与验证脚本，避免“看似支持、实际不可用”

#### 完成标准

- 至少两种真实接入模式可稳定跑通：
  - descriptor 可见
  - discovery 可见
  - dispatch 可达
  - result closure 可完成
- 对外不再需要依赖实现猜测或手工补位

### P0-2 强化安全边界与接口分层

#### 目标

把当前较宽的 runtime API 面收口成最小可控的生产边界。

#### 建议动作

- 明确区分三类接口边界：
  - public ingress
  - internal runtime operations
  - governance / control-plane operations
- 为管理面和治理面接口补齐：
  - 认证
  - 授权
  - 速率限制
  - 审计字段一致性
- 明确 callback 接口的信任模型、来源约束和重试约束

#### 完成标准

- 高风险接口都具备明确的 access boundary
- 不再将内部运维接口默认暴露为宽松公共接口
- callback/result 路径具备清晰的认证与幂等策略说明

### P0-3 冻结受控生产部署口径

#### 目标

明确系统当前“可以怎么用”和“不能怎么宣传”。

#### 建议动作

- 输出正式部署边界文档
- 定义受控生产的推荐形态：
  - single company
  - curated nodes
  - postgres-backed runtime（Stable Self-Host 模式）
  - callback-based result closure
  - manual governance baseline
  - Quickstart/memory 模式作为轻量体验路径，不纳入受控生产基线
- 明确不支持或暂不承诺的形态

#### 完成标准

- 新读者和使用方能在一页文档内理解当前系统适用范围
- 路线图、文档和部署预期不再相互冲突

### P0-4 建立生产基线测试集

#### 目标

把当前分散的测试覆盖收口成“可上线前必须通过”的验证集。

#### 建议动作

建立统一的 production-readiness baseline，至少覆盖：

- API contract tests
- adapter contract tests
- callback idempotency
- ownership return semantics
- catalog freshness / stale behavior
- PostgreSQL persistence path
- invalid actor / malformed callback / unauthorized operation paths

#### 完成标准

- 每次关键分支收口时，都能执行一套固定验证清单
- 生产就绪判断不再依赖口头说明或零散测试截图

---

## 六、P1：扩展性与治理能力收口

### P1-1 明确注册中心 / 发现中心演进方向

#### 目标

在不立即拆独立服务的前提下，先冻结注册与发现的职责边界。

#### 原因

当前 store-backed registration/discovery 已足够支撑受控部署，但未来扩展到更复杂联邦时，它会成为主要演进点。

#### 建议动作

明确以下职责边界：

- Registry 负责什么
- Discovery 负责什么
- Agent Catalog 持久化负责什么
- Catalog Freshness 由谁判断
- Admission / Policy 与 Discovery 的关系是什么

#### 完成标准

- 形成独立设计说明
- 未来是否拆 registry-center，不再依赖临场讨论

### P1-2 冻结 Company / Department / Node / Agent 语义

#### 目标

把组织与能力模型从“可用概念”收口为“可稳定执行的模型”。

#### 建议动作

明确以下约束：

- `company` 是治理与租户边界
- `department` 是能力/责任/安装域，而不是默认 HR 组织树
- `node` 是运行时承载实体
- `agent` 是节点暴露的执行主体
- `capabilities` 只表达能力，不承担组织语义
- `targetable` 只表达是否允许显式点名

#### 完成标准

- 新增或修订文档后，不再出现 department 被同时当作组织、标签、权限域三种不同含义

### P1-3 把 callback-only 闭环增强为“可升级闭环”

#### 目标

保持 callback-based closure 作为当前基线，同时为未来更强闭环能力预留演进接口。

#### 建议动作

- 明确 callback 幂等键约定
- 定义 delivery receipt / ack 语义
- 明确 retry contract
- 为 outbox/inbox 和重放留出字段或事件语义
- 明确 orphan callback / stale callback 的处理策略

#### 完成标准

- 当前不需要大改架构
- 未来增强闭环时不需要推翻现有任务模型

### P1-4 收紧 Runtime 与控制面边界

#### 目标

避免 `LiveRuntime` 继续膨胀为“平台核心 + 运维面 + 试验面”的单体组合根。

#### 建议动作

- 继续拆分 route registration responsibilities
- 明确哪些能力属于 runtime core，哪些属于 ops/control layer
- 明确哪些内嵌能力是 dev-only surface

#### 完成标准

- 新增能力不再默认堆叠到 runtime 主入口上
- 生产面与开发验证面能被清楚区分

---

## 七、P2：联邦平台化演进

### P2-1 外部化注册中心、策略层、控制面

在需要支撑更复杂组织边界时，再把 registry / policy / control-plane 外部化。

### P2-2 引入更强事件流 / 消息总线

仅当 callback-only 无法满足规模、回放、补偿和离线一致性时再进入。

### P2-3 多租户与跨公司信任网络

包括：

- cross-company admission
- tenant isolation
- trust boundary propagation
- policy inheritance

### P2-4 生态资产中心

包括：

- package marketplace
- workflow/template marketplace
- 版本治理中心
- 跨组织安装资产治理

---

## 八、明确哪些事情现在不要急着做

当前不建议优先做以下事项：

1. 为理论上的“双向完美闭环”重写 Runtime Core
2. 立刻把 registry/discovery 拆成独立产品
3. 优先做更完整更漂亮的控制面 UI
4. 把所有 superpowers 演进文档继续当作长期主真源

这些事情不是不做，而是不应先于 P0/P1 的现实问题。

## 九、当前推荐执行顺序

建议按以下顺序推进：

1. 修复真实 Adapter 接入差距
2. 强化安全边界与接口分层
3. 冻结受控生产部署口径
4. 建立生产基线测试集
5. 明确注册中心 / 发现中心演进方向
6. 冻结组织与能力语义
7. 增强 callback-based closure 的演进接口
8. 再决定是否进入更开放的联邦平台化阶段

## 九点五、阶段一本地联邦近期收口输出（已完成）

以下输出已在 2026-04-30 前完成：

- `docs/onboarding/personal-local-federation-runbook.md` — 双模式运行与验证入口
- `docs/onboarding/agent-bootstrap-deployment-guide.md` — 自动部署与启动
- `docs/onboarding/agent-federation-onboarding-guide.md` — Agent 自动加入联邦
- `docs/onboarding/phase-one-local-federation-readiness.md` — 阶段一就绪度判断依据

## 九点六、阶段二多租户联网前置准备输出（已完成）

进入阶段二前的前置设计文档已完成：

- `docs/federation-platform/multi-tenant-federation-boundaries.md` — 阶段二边界判断
- `docs/federation-platform/multi-tenant-trust-and-admission-design.md` — trust/admission/policy 设计前置
- `docs/federation-platform/multi-tenant-closure-and-delivery-semantics.md` — closure/delivery 语义前置
- `docs/federation-platform/multi-tenant-nfr-baseline.md` — 非功能基线前置

## 十、结论

`ec-framework` 当前已经具备受控环境下的真实可用性，但下一阶段最重要的事情不是继续做更多功能，而是：

- 把异构接入做实
- 把安全边界做清
- 把部署边界说清
- 把测试基线固定
- 把注册/发现/组织语义收口

只要 P0 收口完成，系统就可以更有把握地进入“内部生产/试点生产”阶段；P1 收口完成后，才更适合进入“更广义联邦平台”演进。