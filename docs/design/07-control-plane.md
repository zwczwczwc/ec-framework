# 07-控制面与管理平台

## 一、文档定位

本文定义 `ec-framework` 的 Control Plane 与管理平台设计，说明系统在运行时核心之上，如何逐步建设治理、观测、安装管理、审计、审批和运维操作能力。

本文是产品实现文档，不是控制面标准文档。它不会把 Dashboard 写成核心协议，也不会把 UI 存在感误写成系统成立前提。

## 二、依赖标准文档

本文依赖以下标准文档：

- `standards/05-orchestration-governance.md`
- `standards/06-lifecycle-health.md`
- `standards/07-capabilities-install.md`
- `standards/08-observability-security.md`

同时依赖以下产品文档：

- `design/03-runtime-core.md`
- `design/05-package-install.md`
- `design/06-collaboration-flow.md`

## 三、控制面的定位

Control Plane 是产品中的治理与管理层。

它的职责是：

- 观测系统
- 管理系统
- 审批系统
- 运维系统
- 审计系统

但它不是：

- 运行时协议前提
- MVP 启动前提
- 联邦语义本体

这里必须明确：

- Dashboard / Control Plane 属于 Phase 2+ 优化能力。
- 它对长期产品价值非常高。
- 但它不应被写成 MVP 才能开始的先决条件。

## 四、产品目标

Control Plane 的产品目标包括：

1. 提供联邦系统可视化观测。
2. 提供节点、任务、部门、安装包的治理界面。
3. 提供审批、回滚、隔离、替换等操作入口。
4. 提供审计与历史追踪。
5. 为主动进化与扩展管理提供人机协同界面。

## 五、控制面的边界

### 5.1 控制面负责什么

Control Plane 负责：

- 展示运行时状态
- 提供治理命令入口
- 承接安装管理与审批流程
- 展示协作流与阻塞链路
- 管理模板、包、策略与节点资产
- 统一审计与查询

### 5.2 控制面不负责什么

Control Plane 不负责：

- 替代 Runtime Core 维持任务状态机
- 替代 Adapter 执行节点私有协议调用
- 替代 Entry Layer 承接外部业务入口
- 直接成为联邦通信协议本身

控制面是“管理与观察层”，不是“运行语义层”。

## 六、控制面的核心能力域

建议 Control Plane 至少拆分五个能力域：

1. Observability
2. Governance Operations
3. Package & Install Management
4. Collaboration Oversight
5. Audit & Compliance

## 七、能力域设计

### 7.1 Observability

用于展示：

- 节点健康
- 任务状态分布
- 交接链路
- 失败热点
- 延迟、吞吐、队列与负载

它依赖运行时与观测标准提供的数据，不应自行发明另一套底层状态语义。

### 7.2 Governance Operations

用于执行或发起：

- 节点隔离
- 节点恢复
- 节点替换
- 任务取消
- 任务升级
- 策略调整申请
- 高风险动作审批

### 7.3 Package & Install Management

用于：

- 查看可安装包
- 发起安装
- 查看安装计划
- 查看安装历史
- 回滚安装
- 管理模板与能力包版本

### 7.4 Collaboration Oversight

用于：

- 查看主任务链
- 查看子任务树
- 查看 Handoff 路径
- 发现阻塞点
- 人工介入补充输入或审批

### 7.5 Audit & Compliance

用于：

- 查询谁做了什么
- 查询谁批准了什么
- 查询何时发生何种变更
- 输出合规审计视图

## 八、控制面的关键对象模型

控制面建议以以下对象作为主要管理视图：

1. Company
2. Node
3. Agent Role / Main Agent Context
4. Task
5. Handoff Chain
6. Package
7. Installation Record
8. Proposal
9. Approval Record
10. Rollback Record

注意这里展示的是管理视图，不代表控制面重新定义了运行时本体。

## 九、控制面与运行时的接口关系

Control Plane 必须通过 Runtime Core 暴露的查询接口、命令接口和事件接口工作。

建议至少依赖：

- `queryNodes()`
- `queryTasks()`
- `queryHandoffs()`
- `queryHealth()`
- `issueGovernanceCommand()`
- `streamEvents()`
- `queryAuditTrail()`

控制面不应绕过 Runtime 直接修改底层状态存储，否则会破坏一致性。

## 十、控制面与安装系统的关系

安装系统本身可以先以 API / CLI 形式存在。

Control Plane 在 Phase 2+ 中为其提供：

- 图形安装入口
- 版本选择
- 依赖冲突提示
- 审批流程展示
- 回滚入口

这说明控制面是安装体验增强器，而不是安装系统成立前提。

## 十一、控制面与主动进化的关系

Control Plane 将是未来提案制进化能力的重要承载面。

建议支持以下视图：

- Watchdog 观察结论
- Trainer 改进建议
- Proposal 列表
- 审批流状态
- 执行历史
- 回滚记录

但必须守住边界：

- 提案不等于已执行
- UI 上的按钮不等于治理权本体
- 审批链必须与标准 Proposal / Approval / Execution 分离一致

## 十二、为什么控制面不是 MVP 前提

很多系统会误把“能看见”当成“能运行”。

但对 `ec-framework` 来说，真正的 MVP 前提是：

- 能接入
- 能运行
- 能协作
- 能治理基础风险

而不是：

- 已经有一套很完整的可视化平台

因此控制面在产品路线中应定位为：

- 早期保留接口
- 中期形成基础运维视图
- 后期演进为完整管理平台

## 十三、Phase 2+ 建议能力

控制面进入 Phase 2+ 后可重点建设：

1. 节点拓扑视图
2. 主任务链追踪视图
3. 安装市场与资产中心
4. 审批工作台
5. 健康告警中心
6. 回滚与替换操作台
7. 组织与部门结构配置界面

## 十四、Hermes 在控制面中的展示定位

控制面中也必须坚持正确叙述：

- Hermes 是具体高能力节点/进程
- Hermes 可以被展示为重要节点
- Hermes 可以被展示为某些任务链的主协同承担者
- Hermes 不是平台抽象本体图标

也就是说，控制面 UI 不应把 Hermes 画成“唯一中心太阳”，否则会反向误导架构理解。

## 十五、MVP 控制面最小集

虽然完整 Dashboard 不是 MVP 前提，但若要做最小控制视图，建议只做：

1. 节点列表与健康状态
2. 任务列表与状态查询
3. 基础安装记录查询
4. 基础审计记录查询

这类最小能力可帮助运维和调试，但不应拖慢 Runtime / Adapter / Entry 的 MVP 完成。

## 十六、总结

Control Plane 的本质是：

- 它让系统被看见。
- 它让治理可操作。
- 它让安装、审计、审批和回滚有统一管理面。

但必须一直记住：

- 它不是运行时本体。
- 它不是 MVP 协议前提。
- 它是 Phase 2+ 的产品放大器与治理加速器。
