# 09-产品实施计划

> **状态：历史基线（2026-04-29）**。本文档描述的所有阶段（Stage A-E、M1-M5、Phase 1.5-4）已全部完成。本文保留为历史参考，不代表当前活跃的执行指导。
> 如需查看最新项目状态，请参考 `docs/plans/mvp-progress.md` 与 `docs/plans/post-mvp-roadmap.md`。

## 一、文档定位

本文是 `ec-framework` 的产品实施计划，重点面向落地执行，说明从当前现有资产出发，如何把文档中的架构逐步转化为真实可运行产品。

本文不是抽象路线图，而是偏实施与交付管理的产品计划文档。它强调顺序、阶段、依赖、里程碑、风险和落地策略。

## 二、依赖标准文档

本文依赖以下标准文档：

- `standards/00-overview.md`
- `standards/03-organization-runtime.md`
- `standards/04-communication-task.md`
- `standards/05-orchestration-governance.md`
- `standards/07-capabilities-install.md`
- `standards/08-observability-security.md`

同时依赖以下产品文档：

- `Agent联邦架构文档总领.md`
- `design/00-overview.md`
- `design/01-architecture.md`
- `design/02-entry-layer.md`
- `design/03-runtime-core.md`
- `design/04-adapter-layer.md`
- `design/05-package-install.md`
- `design/06-collaboration-flow.md`
- `design/07-control-plane.md`
- `design/08-mvp-planning.md`

## 三、当前现实起点

当前实施不是从零起步，而是建立在以下现实资产之上：

1. Hermes
2. OpenClaw nodes
3. Hermes Bridge
4. Tailscale
5. 已完成的标准层与产品架构文档

因此实施计划应遵循现实主义原则：

- 优先纳入现有资产
- 优先形成真实可跑链路
- 不为了抽象纯洁而无限推迟落地

## 四、实施总目标

实施总目标可以分为三层：

### 4.1 技术目标

- 构建可运行的联邦底座
- 打通入口、运行时、适配器、安装四大骨架

### 4.2 产品目标

- 让现有节点资产进入同一产品体系
- 让任务可以跨节点协作
- 让模板和能力包可安装

### 4.3 管理目标

- 为 Phase 2+ 控制面与治理增强留下稳定接口
- 让后续扩展不需要推翻 MVP

## 五、实施原则

实施建议统一遵守以下原则：

1. 先主链，后边角
2. 先运行，后美化
3. 先接口稳定，后高级优化
4. 先接入现有资产，后引入更多理想化角色
5. 先保证可审计，后扩大自动化

## 六、实施前冻结门槛

在进入代码骨架初始化与真实实现前，应先冻结以下五项硬约束：

1. Runtime canonical object model
2. 最小 Adapter Contract
3. 高风险动作治理矩阵
4. 实现形态与技术选型冻结稿
5. 非功能性需求与部署约束冻结稿

这五项不是“补充说明”，而是实施前门槛。

如果缺少其中任意一项，后续实现极易出现：

- Runtime 内部对象命名漂移
- adapter 私有语义反向污染平台
- install / replace / isolate / rollback 等高风险动作缺少统一治理边界

### 6.1 冻结门槛与对应文档

- canonical object model 见 `design/03-runtime-core.md`
- 最小 Adapter Contract 见 `design/04-adapter-layer.md`
- 高风险动作治理矩阵见本节
- 实现形态与技术选型冻结稿见 `constraints/01-tech-stack.md`
- 非功能性需求与部署约束冻结稿见 `constraints/02-deployment-constraints.md`

### 6.2 高风险动作治理矩阵

| 动作 | 风险级别 | Proposal | Approval | Execution | Audit |
|------|----------|----------|----------|-----------|-------|
| Department Package install | medium | 必须 | 必须，可为策略自动批准 | 必须记录执行结果 | 必须 |
| Department Package rollback | high | 必须 | 必须 | 必须记录回滚范围与结果 | 必须 |
| Node isolate | high | 必须 | 必须 | 必须记录触发原因与影响节点 | 必须 |
| Node replace | high | 必须 | 必须 | 必须记录替换前后责任转移 | 必须 |
| Force leave / force remove | high | 必须 | 必须 | 必须记录未完成任务影响 | 必须 |
| Cross-company privileged handoff | high | 必须 | 必须 | 必须记录权限依据与目标 | 必须 |
| Adapter credential rotate | medium | 必须 | 可按策略批准 | 必须记录变更窗口 | 必须 |
| Health-based auto reroute | medium | 必须预定义策略 | 可由策略预批准 | 必须记录路由决策 | 必须 |

### 6.3 治理矩阵的执行约束

实施阶段必须明确：

- Proposal / Approval / Execution 三者不能在语义上混为一步
- “系统自动执行”也必须可回溯到明确策略或先验批准
- 任何高风险动作都必须形成可查询 audit trail
- adapter 不得绕过 runtime 与治理钩子直接落高风险动作

## 七、实施分阶段任务

### 7.1 阶段 A：接口与骨架建立

目标：

- 落实代码级模块边界
- 定义内部契约
- 冻结最小运行链路

主要任务：

1. 建立 Entry Layer 模块骨架
2. 建立 Runtime Core 模块骨架
3. 建立 Adapter Contract
4. 建立 Package / Install 模块骨架
5. 定义统一事件、任务、节点内部对象模型

交付物：

- 代码仓内基础模块结构
- 内部接口定义
- 最小可编译运行框架

### 7.2 阶段 B：最小联邦链路打通

目标：

- 打通从入口到运行时到现实节点的第一条真实链路

主要任务：

1. 实现一类人类入口
2. 实现 Runtime 的任务创建与状态推进
3. 实现 Hermes Adapter
4. 让 Hermes 可接收任务并返回结果
5. 建立基础日志与 trace

交付物：

- 第一条可运行的真实主链
- 基本任务查询能力

### 7.3 阶段 C：多节点联邦与交接

目标：

- 打通跨节点协作与标准交接

主要任务：

1. 实现 OpenClaw Adapter
2. 实现 Hermes Bridge Adapter
3. 实现 Handoff Router
4. 实现跨节点责任链记录
5. 实现基础健康与隔离逻辑

交付物：

- 跨节点任务链
- 可追踪交接记录
- 基础节点健康视图数据

### 7.4 阶段 D：安装系统与部门包

目标：

- 让资产真正装入系统

主要任务：

1. 实现 Package Registry
2. 实现 Manifest 解析和兼容性校验
3. 实现基础安装计划与执行器
4. 实现基础回滚
5. 接入第一批 Department Package

交付物：

- 可安装的模板/技能包体系
- 可审计安装历史

### 7.5 阶段 E：治理增强与最小控制面

目标：

- 提供基础运营与治理视图

主要任务：

1. 增强 ACL / 审计钩子
2. 增强审批与高风险操作拦截
3. 提供最小节点/任务查询界面
4. 提供基础安装记录界面

交付物：

- 最小可用管理界面
- 审计与安装视图

## 七、建议实施顺序

建议实施顺序严格按以下链路推进：

1. Entry Contract
2. Runtime Core
3. Hermes Adapter
4. OpenClaw Adapter
5. Handoff Router
6. Package / Install
7. Governance Hooks
8. Minimal Control Plane

不要把顺序改成：

1. 先做完整 Dashboard
2. 再补底层 Runtime

这种顺序风险很高，容易产生“界面有了、底层不稳”的倒挂。

## 八、关键里程碑

建议以以下里程碑推进：

### M1：单节点链路跑通

验收标准：

- 外部请求进入系统
- Runtime 接收并创建任务
- Hermes 节点完成任务处理
- 日志与 trace 可查

### M2：跨节点交接跑通

验收标准：

- Hermes 与 OpenClaw nodes 间可协作
- Handoff 责任链可追踪
- 错误与取消可回流

### M3：包安装跑通

验收标准：

- 一个 Department Package 可被安装
- 依赖可校验
- 安装结果可查询
- 安装失败可回滚

### M4：基础治理可用

验收标准：

- 基础 ACL 生效
- 节点健康可查询
- 高风险安装有审批钩子
- 基础审计记录完整

### M5：最小控制面上线

验收标准：

- 节点与任务状态可视查询
- 安装与审计记录可查看

## 九、角色与分工建议

从实施角度，建议至少按以下工作流组织：

1. 架构负责人
2. Runtime 实现负责人
3. Adapter 实现负责人
4. Package / Install 实现负责人
5. 观测与治理负责人
6. 控制面后续负责人

这样可以避免所有工作都围绕单一“万能节点”思维展开。

## 十、风险与缓解策略

### 10.1 风险：Hermes 角色被误写成平台本体

缓解：

- 文档与代码命名中坚持 Hermes 为 adapter target / high-capability node
- Main Agent 仍作为角色语义处理

### 10.2 风险：控制面抢跑

缓解：

- 明确把 Dashboard 放到 Phase 2+
- 所有前端需求先验证是否阻塞底层 MVP

### 10.3 风险：Adapter 污染 Runtime

缓解：

- 坚持统一 Adapter Contract
- Runtime 不直接依赖节点私有协议

### 10.4 风险：安装系统过晚导致产品难以装配

缓解：

- 在 MVP 后半段就启动安装系统骨架
- 不把安装能力完全后置到控制面阶段

### 10.5 风险：观测与审计不足

缓解：

- 从第一条主链开始就记录 trace、task、handoff 关联
- 不等待完整控制面再补审计

## 十一、成功判定

实施成功不应只看“代码量”或“页面数”，而应看以下五件事是否成立：

1. 真实任务能从入口进来
2. 真实节点能被纳入联邦运行
3. 真实协作能跨节点推进
4. 真实资产能被安装与回滚
5. 真实运行过程能被观察与治理

## 十二、总结

`ec-framework` 的实施计划本质上是把抽象设计压缩成一条可执行主链：

- 先接住请求
- 再管理运行时
- 再接入现实节点
- 再装配模板和能力
- 最后把治理与控制面做厚

最重要的两条执行纪律是：

- Hermes 是关键接入资产，但不是平台同义词。
- 控制面是重要增强层，但不是 MVP 前提。
