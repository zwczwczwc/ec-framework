# Agent联邦架构文档总领

## 一、文档定位

本文是 `ec-standards` 与 `ec-framework-docs` 两套文档体系之间的总领文档，用于回答三个问题：

1. 整个 Agent 联邦体系到底分成哪两层。
2. 标准层与产品层分别负责什么，不负责什么。
3. 读者应该按什么顺序阅读文档，才能快速建立统一认知。

本文不是新的标准文档，也不是新的实现文档。它的职责是把已有文档体系串起来，避免后续阅读时出现角色混淆、层次混淆和阶段混淆。

## 二、体系总览

整个体系分为两大部分：

- `ec-standards`：标准层，回答”一个兼容的 Agent 联邦系统在语义上应该意味着什么”。
- `ec-framework-docs`：产品层，回答”如何把这些标准做成一个可部署、可接入、可运行、可治理的产品”。

两者关系不是并列替代，而是上位约束与下位实现的关系。

可以用一句话概括：

- `ec-standards` 定义边界。
- `ec-framework-docs` 落地边界。

## 三、标准层与产品层的分工

### 3.1 标准层负责什么

标准层负责定义：

- 核心概念与术语。
- 入口、节点、Agent、主协同角色等实体语义。
- 通信、任务、交接、编排、治理、生命周期等通用约束。
- 能力包、模板、安装等生态扩展标准。
- 可观测性、安全、标准演进等长期稳定边界。

标准层不负责：

- 指定唯一技术栈。
- 指定唯一部署方式。
- 指定某个具体产品的 UI、控制台或包管理器实现。
- 把某个现有节点或服务的实现细节直接上升为标准定义。

### 3.2 产品层负责什么

产品层负责定义：

- 入口层如何承接外部请求。
- 运行时核心如何做注册、发现、路由、生命周期与协作。
- Adapter 层如何接入 Hermes、OpenClaw nodes、Hermes Bridge 等异构资产。
- Department Package 与安装系统如何把模板和能力资产真正装进系统。
- 主动工作、协作流、控制面、实施计划与阶段路线。

产品层不负责：

- 改写标准层的核心术语含义。
- 把单一产品实现误写成唯一合法标准。
- 把控制台 UI 误当成 MVP 的协议前提。

## 四、最关键的三条总原则

### 4.1 Hermes 不是抽象 Main Agent 本体

这是整个产品设计里最容易混淆的一点。

必须明确：

- `Main Agent` 是标准层中的抽象角色概念。
- `Hermes` 是产品层中的具体高能力节点或高能力进程。
- Hermes 可以在某些上下文承担主协同职责，但 Hermes 不等于抽象 Main Agent 本身。

因此：

- 不能把 Hermes 写成整个平台的同义词。
- 不能把 Hermes 写成联邦系统的抽象中心本体。
- 不能让平台定义绑定死在单一 Hermes 实现上。

### 4.2 Dashboard / Control Plane 不是 MVP 前提

控制面与 Dashboard 很重要，但它们属于 Phase 2+ 的产品优化能力，不是 MVP 启动前提。

MVP 的核心前提应优先放在：

- 入口承接。
- 运行时联邦。
- 异构节点接入。
- 基本注册、发现、任务路由与生命周期管理。
- 基础可观测与治理钩子。

而不是先做一套完整的图形控制台，再回头补底层运行语义。

### 4.3 产品文档必须显式引用依赖标准

`ec-framework-docs` 的每篇实现文档都应该明确写出自己依赖哪些标准文档，而不是隐含依赖。

这样做有三个好处：

- 可以防止产品层偷偷改写标准含义。
- 可以帮助实现者快速定位上位约束。
- 可以让未来的版本演进知道影响链路。

## 五、文档结构

整个文档体系按层级组织如下：

```
docs/
├── index.md                          # 文档导航入口
├── Agent联邦架构文档总领.md           # 本文档
│
├── standards/                        # 标准层（ec-standards）
│   ├── 00-overview.md                # 标准总览
│   ├── 01-core-model.md             # 核心概念模型
│   ├── 02-entry-interaction.md      # 入口与交互标准
│   ├── 03-organization-runtime.md   # 组织与运行时实体
│   ├── 04-communication-task.md     # 通信与任务协议
│   ├── 05-orchestration-governance.md # 编排与治理
│   ├── 06-lifecycle-health.md       # 生命周期与健康
│   ├── 07-capabilities-install.md   # 能力、模板与安装
│   ├── 08-observability-security.md # 可观测性与安全
│   └── 09-evolution-roadmap.md      # 标准演进路线图
│
├── design/                           # 设计层（ec-framework-docs）
│   ├── 00-overview.md                # 产品总览
│   ├── 01-architecture.md           # 系统架构
│   ├── 02-entry-layer.md            # 入口层设计
│   ├── 03-runtime-core.md           # 运行时核心设计
│   ├── 04-adapter-layer.md          # Adapter 层设计
│   ├── 05-package-install.md        # Package 与安装系统
│   ├── 06-collaboration-flow.md     # 主动工作与协作流
│   ├── 07-control-plane.md          # 控制面与管理平台
│   ├── 08-mvp-planning.md           # MVP 与阶段规划
│   └── 09-implementation-plan.md    # 产品实施计划
│
├── constraints/                      # 约束层（技术选型与部署约束）
├── plans/                            # 计划层（实施计划与进度追踪）
├── reports/                          # 报告层（代码评审等报告）
└── test-resources/                   # 测试资源（部署说明与运行手册）
```

标准层与设计层是本文的核心范畴。`constraints/`、`plans/`、`reports/`、`test-resources/` 为辅助性文档，分别承载技术选型约束、实施计划与进度、第三方评审报告、以及外部依赖部署说明。

## 六、推荐阅读顺序

### 6.0 按角色推荐的阅读路径

不同角色适合不同的阅读起点，建议如下：

| 角色 | 推荐阅读顺序 | 目的 |
|------|--------------|------|
| 架构设计者 | 总领 → `standards/00` → `standards/01-09` → `design/00-01` | 先掌握标准边界，再理解产品如何落地标准 |
| 运行时实现者 | 总领 → `standards/01-06` → `design/01-04` → `design/08-09` | 聚焦协议、实体、运行时、Adapter 和 MVP 落地 |
| 模板/部门包作者 | 总领 → `standards/07` → `design/05-06` | 聚焦 Department Template、Manifest、安装与主动工作协作流 |
| 审查/治理维护者 | 总领 → `standards/05-08` → `design/03` → `design/07-09` | 聚焦治理、质量门控、安全、可观测与控制面 |

### 6.1 初次理解整个体系

推荐顺序：

1. `Agent联邦架构文档总领.md`
2. `standards/00-overview.md`
3. `design/00-overview.md`
4. `design/01-architecture.md`

这样可以先建立”标准在上、产品在下”的总框架。

### 6.2 理解底层语义与运行时

推荐顺序：

1. `standards/01-core-model.md`
2. `standards/02-entry-interaction.md`
3. `standards/03-organization-runtime.md`
4. `standards/04-communication-task.md`
5. `standards/05-orchestration-governance.md`
6. `standards/06-lifecycle-health.md`
7. `design/02-entry-layer.md`
8. `design/03-runtime-core.md`
9. `design/04-adapter-layer.md`

### 6.3 理解生态资产、安装与后续产品化

推荐顺序：

1. `standards/07-capabilities-install.md`
2. `standards/08-observability-security.md`
3. `design/05-package-install.md`
4. `design/06-collaboration-flow.md`
5. `design/07-control-plane.md`
6. `design/08-mvp-planning.md`
7. `design/09-implementation-plan.md`

## 七、ec-framework 的正确产品边界

`ec-framework-docs` 所描述的产品边界可以被概括为五层：

1. Entry Layer
2. Runtime / Federation Layer
3. Adapter Layer
4. Control Plane
5. Department Package Layer

其中优先级顺序不是按视觉存在感，而是按产品落地顺序：

1. 先把 Entry、Runtime、Adapter 做出来。
2. 再把 Department Package 与安装系统做成标准化产品能力。
3. 最后再把 Control Plane 做成成熟治理界面与运营系统。

这也是为什么 Dashboard 不是 MVP 前提。

## 八、当前现实资产在产品中的位置

当前已有现实资产包括：

- Hermes
- OpenClaw nodes
- Hermes Bridge
- Tailscale

这些资产在产品里的正确位置是：

- Hermes：一个具体高能力节点或进程，是重要接入对象，不是平台本体。
- OpenClaw nodes：一类现实业务节点，是 Adapter 层的重要接入目标。
- Hermes Bridge：桥接资产，适合作为 Adapter 层中的桥接组件来源。
- Tailscale：底层网络可达性基础设施，不等于联邦协议本身。

这四者都很重要，但都不应直接重写平台抽象层定义。

## 九、后续写作与实现约束

后续所有 `ec-framework` 文档、实现和计划，建议统一遵守以下约束：

1. 每篇产品文档开头都写清楚依赖的标准文档。
2. 凡是提到 Hermes，都明确写为”具体高能力节点/进程”。
3. 凡是提到 Main Agent，都明确写为”标准抽象角色”。
4. 凡是提到 Dashboard 或控制面，都明确阶段定位，不得误写为 MVP 协议前提。
5. 凡是涉及安装、模板、能力包，都要区分”资产层”与”运行时实体层”。
6. 凡是涉及主动进化、自动调整、自动治理，都要遵守 Proposal / Approval / Execution 分离原则。

## 十、标准层与产品层映射关系

下表给出一份总览级映射，帮助读者快速理解”哪个产品文档主要实现哪些标准文档”。

| 产品文档 | 主要依赖的标准文档 | 说明 |
|----------|--------------------|------|
| `design/00-overview.md` | `standards/00`、`01`、`09` | 定义产品定位、边界与阶段目标 |
| `design/01-architecture.md` | `standards/00`、`01`、`03`、`07`、`08` | 给出 Entry/Runtime/Adapter/Control Plane/Package 的产品分层 |
| `design/02-entry-layer.md` | `standards/01`、`02`、`04`、`08` | 落地 Entry 与 Entry Adapter |
| `design/03-runtime-core.md` | `standards/03`、`04`、`05`、`06`、`08` | 落地 Registry、Routing、Lifecycle、ACL、Watchdog Bus |
| `design/04-adapter-layer.md` | `standards/01`、`03`、`04`、`06` | 落地 Hermes/OpenClaw/其他节点接入契约 |
| `design/05-package-install.md` | `standards/07`、`03`、`06` | 落地模板、Manifest、安装与升级路径 |
| `design/06-collaboration-flow.md` | `standards/05`、`06`、`08` | 落地主动提议、协作流和 Watchdog 信号参与 |
| `design/07-control-plane.md` | `standards/08`、`07`、`09` | 落地控制面、观测面与治理入口 |
| `design/08-mvp-planning.md` | `standards/09`、`04`、`05`、`06` | 把标准分阶段映射到可交付产品里程碑 |
| `design/09-implementation-plan.md` | `standards/09` + 全部核心标准 | 把产品层变成实际执行顺序和模块依赖 |

## 十一、总结

整个 Agent 联邦体系的最核心认知可以被压缩为六句话：

- 标准层定义语义，产品层负责落地。
- 产品不能反向改写标准。
- Hermes 是具体高能力节点，不是抽象 Main Agent 本体。
- Main Agent 是角色，不是产品名。
- Dashboard 是控制面能力，不是 MVP 的先决条件。
- 任何产品文档都应显式说明其依赖的标准文档。

有了这六条共识，后续所有产品设计、实现拆分、阶段规划和治理边界都会清晰很多。
