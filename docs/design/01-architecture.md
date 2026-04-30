# 01-系统架构

## 一、文档定位

本文从产品层视角定义 `ec-framework` 的系统架构分层，重点说明以下五层：

- Entry Layer
- Runtime / Federation Layer
- Adapter Layer
- Department Package Layer
- Control Plane

本文描述的是产品实现结构与职责边界，不重写 `ec-standards` 的核心语义。

### 1.1 依赖标准文档

本文主要依赖以下标准文档：

- `standards/00-overview.md`
- `standards/01-core-model.md`
- `standards/03-organization-runtime.md`
- `standards/07-capabilities-install.md`
- `standards/08-observability-security.md`

其中：

- `01` 提供 Company / Node / Agent / Main Agent 等核心概念边界。
- `03` 提供 Company Card、Node Card、Node Registry Contract 等运行时实体标准。
- `07` 提供 Department Package Layer 所依赖的模板与安装标准。
- `08` 提供 Control Plane 与治理能力所依赖的观测、安全与进化边界。

## 二、架构总览

`ec-framework` 的产品架构目标，不是把所有东西塞进一个“大中台”，而是把现实资产、协议运行时、适配器与后续控制面清晰分层。

其核心思路是：

- 入口负责接住外部请求与外部交互。
- 运行时负责联邦语义与节点协作。
- 适配层负责连接现实中的异构节点与桥接资产。
- 控制平面负责观察、治理与运维。
- 部门包层负责模板、技能与扩展资产装配。

## 三、ASCII 架构图

```text
+-------------------------------------------------------------------+
|                           Control Plane                           |
|   Dashboard / Governance / Ops / Install / Audit / Rollback      |
+-------------------------------+-----------------------------------+
                                |
+-------------------------------v-----------------------------------+
|                    Runtime / Federation Layer                     |
|  Registry / Discovery / Lifecycle / Routing / Handoff / Health   |
|  ACL / Auth / Replacement / Federation Coordination              |
+-----------+---------------------------+---------------------------+
            |                           |
            |                           |
+-----------v-----------+   +-----------v--------------------------+
|      Entry Layer      |   |            Adapter Layer             |
|  User Entry / API /   |   |  Hermes Adapter / OpenClaw Adapter   |
|  Webhook / External   |   |  Hermes Bridge Adapter / Future      |
|  Interaction Gateways |   |  Node Adapters                       |
+-----------------------+   +-------------------+------------------+
                                                |
                           +--------------------v------------------+
                           |        Real Nodes / External Assets    |
                           |  Hermes / OpenClaw Nodes / Others      |
                           +----------------------------------------+

+-------------------------------------------------------------------+
|                     Department Package Layer                      |
| Templates / Skill Packs / Department Packages / Install Assets    |
+-------------------------------------------------------------------+
```

### 3.1 如何理解这张图

这张图有两个关键点：

1. Hermes 不在平台中心，而在适配目标一侧。
   这表示 Hermes 是一个高能力节点或高能力进程的现实实现对象，经由 Adapter Layer 被纳入平台，而不是平台本体。

2. Department Package Layer 是资产层，不是运行时核心。
   它为系统提供可安装模板与能力包，但不直接替代 Runtime / Federation Layer 的职责。

## 四、Entry Layer

### 4.1 定义

`Entry Layer` 是产品对外承接交互的入口层，负责接住来自用户、外部系统、API、Webhook 或其他交互通道的输入。

### 4.2 主要职责

Entry Layer 主要负责：

- 接收外部请求与外部会话。
- 做入口级协议归一与上下文整理。
- 把输入转换为 Runtime / Federation Layer 可理解的任务或事件语义。
- 管理入口级鉴权、限流、基础校验与接入边界。

### 4.3 不负责什么

Entry Layer 不应承担：

- 联邦调度主逻辑。
- 节点注册与发现。
- 扩展包安装。
- 全局治理审批。

否则入口层会退化成“大一统应用层”，破坏架构边界。

### 4.4 典型对象

在当前产品背景下，Entry Layer 可包括：

- 统一用户入口。
- API 网关。
- Webhook 接入点。
- 外部系统对接入口。

如果 Hermes 在产品中承担统一入口角色，那么它是 Entry Layer 的一个高能力入口目标，而不是整层的同义词。

## 五、Runtime / Federation Layer

### 5.1 定义

`Runtime / Federation Layer` 是产品的核心运行时与联邦层，负责把节点、Agent、任务、生命周期、发现与协作语义真正运行起来。

### 5.2 主要职责

这一层负责：

- Node 注册与发现。
- Agent 运行时编排。
- 任务与 Handoff 路由。
- 生命周期与健康状态管理。
- ACL / Auth 的运行时执行。
- join / leave / replacement 等联邦动作。
- 联邦范围内的主协调与跨节点协作。

### 5.3 为什么它是系统核心

没有这一层，产品只会剩下：

- 若干入口。
- 若干桥接器。
- 若干具体节点。

但这些组件不会真正形成一个联邦系统。

Runtime / Federation Layer 的价值就在于把现实资产组织成“一个有共同协议语义与治理边界的系统”。

### 5.4 不负责什么

这一层不应直接承担：

- 所有具体节点的私有实现细节。
- 前端控制台展示逻辑。
- 模板资产内容创作。

## 六、Adapter Layer

### 6.1 定义

`Adapter Layer` 是产品中的适配层，用于把现实中的异构节点、现有桥接资产或第三方实现，接入到 `ec-framework` 的运行时与联邦语义中。

### 6.2 主要职责

这一层主要负责：

- 把外部节点映射为平台可理解的 Node 能力。
- 把外部调用方式映射为统一任务或交接语义。
- 隔离不同实现之间的协议差异。
- 保护 Runtime / Federation Layer 不被特定节点实现绑死。

### 6.3 当前重要适配目标

当前产品中，Adapter Layer 的典型目标包括：

- Hermes Adapter
- OpenClaw Adapter
- Hermes Bridge Adapter

这三者都不是平台本体，而是“接入平台的对象或接入它们的桥梁”。

### 6.4 Hermes 的架构定位

这里再次强调：

- Hermes 是 Adapter Layer 的重要目标之一。
- Hermes 是高能力节点或高能力进程。
- Hermes 不是平台本身，也不是 Runtime / Federation Layer 的别名。

这样设计的好处是：

- 平台可以不依赖单一 Hermes 实现而存在。
- 平台未来可接入其他高能力节点。
- Hermes 可以升级、替换、并存，而不重写平台定义。

## 七、Control Plane

### 7.1 定义

`Control Plane` 是产品中的控制平面，负责从管理者视角观察、治理、安装、审计、审批与回滚整个系统。

### 7.2 主要职责

Control Plane 负责：

- 系统可视化观察。
- 节点与部门治理。
- 扩展安装与审批入口。
- 风险告警与审计查询。
- 回滚与替换控制。
- 策略配置与治理面操作。

### 7.3 MVP 定位

Control Plane 很重要，但不是 MVP 的协议前提。

也就是说：

- MVP 可以先没有完整 Dashboard。
- 但不代表产品未来不需要控制平面。

正确顺序是：

- 先建立 Runtime / Federation Layer。
- 再在其上建立 Control Plane。

### 7.4 边界要求

Control Plane 不应直接变成运行时数据面本身。

它应该控制、观察和治理运行时，而不是与运行时语义完全混在一个难以拆分的实现中。

## 八、Department Package Layer

### 8.1 定义

`Department Package Layer` 是产品中的部门包与扩展资产层，用于承载：

- 部门模板。
- 技能包。
- 安装包。
- 扩展清单。
- 部门级装配资产。

### 8.2 主要职责

这一层负责：

- 存放与管理部门结构模板。
- 存放与管理技能包和能力资产。
- 为安装器提供包声明与内容源。
- 为控制平面提供可安装对象。

### 8.3 与运行时的边界

Department Package Layer 提供的是“可安装资产”，不是“运行中的部门实例”。

因此它不直接承担：

- 节点生命周期。
- 任务执行。
- 心跳续约。
- 联邦发现。

这些仍属于 Runtime / Federation Layer。

## 九、层与层之间的关系

### 9.1 Entry Layer 与 Runtime / Federation Layer

关系是：

- Entry 负责接入。
- Runtime 负责真正编排与协作。

入口不应直接绕开运行时语义去私接节点。

### 9.2 Adapter Layer 与 Runtime / Federation Layer

关系是：

- Adapter 把异构实现翻译成运行时可以接受的形式。
- Runtime 负责统一语义与联邦规则。

适配器不应擅自重写核心联邦协议。

### 9.3 Control Plane 与 Runtime / Federation Layer

关系是：

- Control Plane 观察并治理 Runtime。
- Runtime 提供事实与执行接口给 Control Plane。

### 9.4 Department Package Layer 与 Control Plane

关系是：

- Department Package Layer 提供资产。
- Control Plane 提供审批、安装、管理与可视化入口。

## 十、架构边界总结

可以把 `ec-framework` 的五层边界总结为：

- Entry Layer：负责进入。
- Runtime / Federation Layer：负责联邦运行。
- Adapter Layer：负责接入异构现实资产。
- Control Plane：负责治理与观察。
- Department Package Layer：负责资产与装配。

其中最重要的非混淆点是：

- Hermes 是一个适配目标和高能力节点，不是平台本身。
- Dashboard 是控制平面能力，不是 MVP 核心运行时。

这两个边界一旦保持清楚，后续产品扩展就会稳定得多。

*版本建议：v1.0*
