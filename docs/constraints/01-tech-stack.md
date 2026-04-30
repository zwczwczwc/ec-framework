# 01-实现形态与技术选型冻结稿

## 一、文档定位

本文是 `ec-framework` 在进入正式开发前的实现级冻结文档，用于回答以下问题：

1. `ec-framework` 的各层最终以什么形态实现。
2. Runtime、Entry、Adapter、Install、Control Plane 分别采用什么进程模型与交付形式。
3. 主语言与辅助语言如何选择。
4. CLI、HTTP API、daemon、独立服务、MCP、skill 在系统中的边界分别是什么。
5. 这些选择如何支撑 MVP，以及如何为 Phase 2+ 的对外开放服务做准备。

本文不是 standards 文档，不定义上位语义；也不是单纯的实施排期文档，而是实现形态与技术路线冻结稿。

## 二、依赖文档

本文依赖以下当前真源文档：

- `Agent联邦架构文档总领.md`
- `design/01-architecture.md`
- `design/02-entry-layer.md`
- `design/03-runtime-core.md`
- `design/04-adapter-layer.md`
- `design/05-package-install.md`
- `design/07-control-plane.md`
- `design/08-mvp-planning.md`
- `design/09-implementation-plan.md`
- `plans/implementation-plan.md`

## 三、冻结目标

这份文档冻结的是实现形态，而不是冻结未来所有技术细节。

本文要求达到的效果是：

- 开发者知道每一层是库、CLI、服务、daemon 还是 UI。
- 团队不会在 Runtime 是否应该做成 CLI 还是长期运行服务上反复摇摆。
- 团队不会把 MCP、skill、bridge 误写成平台本体。
- 团队可以据此开始建立真实代码仓和工程骨架。

## 四、实现形态总览

`ec-framework` 在 MVP 阶段建议按以下形态实现：

| 层 | 推荐实现形态 | 说明 |
|----|--------------|------|
| Entry Layer | HTTP API + CLI 双入口 | 统一承接外部请求与本地操作入口 |
| Runtime / Federation Layer | 独立长期运行服务 / daemon | 平台核心运行时，长期维护状态与调度 |
| Adapter Layer | 以 Runtime 内嵌 adapter 模块为主，必要时允许独立 bridge/service | 吸收异构差异，优先减少跨进程复杂度 |
| Package / Install Layer | CLI-first + 内部 API | 先保证可安装、可回滚、可审计 |
| Control Plane | Phase 2+ 的独立 Web 管理面 | 后置，不阻塞 MVP |

## 五、为什么 Runtime 必须是独立长期运行服务

Runtime Core 不建议实现为一次性 CLI 命令，也不建议在 MVP 阶段把它做成 skill 集合或 MCP server 本体。

原因如下：

1. Runtime 需要维护长期存在的运行时状态。
   包括 Node 注册、生命周期、健康状态、任务状态、handoff 记录、审计事件。

2. Runtime 需要承接异步回流。
   Hermes、OpenClaw、Bridge、事件流、安装执行、治理动作都可能以异步方式回流。

3. Runtime 后期要承接对外开放服务。
   一旦对外提供网站、API 与任务服务，Runtime 的服务化形态必须从一开始就成立。

4. Runtime 需要成为系统的唯一核心语义中枢。
   如果它只是 CLI 命令集合，状态一致性、生命周期协调、异步调度都会很快失控。

因此，Runtime Core 在 MVP 阶段冻结为：

- 独立长期运行进程
- 对外提供内部 API
- 对内维护运行状态与调度能力
- 可被 CLI、Entry、Install、Control Plane 调用

## 六、技术选型冻结

### 6.1 主推荐方案

| 子系统 | 推荐语言 |
|--------|----------|
| Runtime Core | Go |
| Entry Layer | TypeScript |
| Control Plane | TypeScript |
| CLI / 管理工具 | TypeScript |
| 核心 Adapter | 优先 Go，必要时允许 TypeScript bridge |
| Install / Package | Go 或 TypeScript，优先跟随 Runtime 的核心执行接口 |

### 6.2 选择 Go 作为 Runtime Core 的原因

选择 Go 作为 Runtime Core 的原因不是“喜欢 Go”，而是它最适合当前目标：

1. Runtime 是长期运行服务，Go 对这一类进程非常稳。
2. 后续计划对外开放网站与服务，Go 在 API 服务、并发处理、部署、资源占用上更适合平台核心。
3. Docker 化、单二进制交付、多环境部署和后续横向扩容都比较自然。
4. Runtime 的对象、状态机、registry、health、handoff 等更适合放在一个严谨的强类型服务内核中。

### 6.3 为什么不把所有层都统一成 Go

不建议“一切都 Go”。

原因：

- Entry / Control Plane / CLI / tooling 往往需要更快的迭代速度和更丰富的生态支持。
- 未来的管理台、外部工具、前端交互层更适合 TypeScript 生态。
- 把所有内容都压进 Go，会提高 UI、脚本、工具侧的开发阻力。

因此建议是：

- 以 Go 承担平台运行时内核。
- 以 TypeScript 承担管理面、入口适配面、工具面与部分桥接面。

### 6.4 为什么不把 Runtime 主体放在 TypeScript

不是 TypeScript 不行，而是当前项目方向更适合 Go Runtime。

如果未来要：

- 对外开放服务
- 承载更多真实节点
- 承担更多异步状态与并发事件
- 考虑长时间运行、资源稳定、容器化扩容

那么用 Go 作为 Runtime 主体更稳，更少后悔。

## 七、CLI、HTTP API、daemon、MCP、skill 的边界

### 7.1 CLI 的定位

CLI 是运维、开发、安装与调试入口，不是 Runtime 本体。

CLI 适合承担：

- 本地开发启动
- 诊断与调试
- 安装与回滚命令
- 手工查询与治理命令
- 环境初始化

CLI 不应承担：

- 长期运行状态中心
- 异步主调度核心
- 多节点持久注册中心

### 7.2 HTTP API 的定位

HTTP API 是 MVP 阶段最重要的标准化入口之一。

它适合承担：

- 人类入口
- 系统入口
- 对外服务入口
- Runtime 内部控制面与工具调用入口

### 7.3 daemon / service 的定位

daemon / service 是 Runtime 的正式存在形态。

它适合承担：

- 运行状态维护
- 任务调度
- 异步回流处理
- adapter 接入协调
- 生命周期与健康协调

### 7.4 MCP 的定位

MCP 在这里应被视为一种接入协议或桥接方式，而不是 Runtime Core 的主体形态。

冻结结论：

- 允许 adapter 层桥接 MCP server
- 不把 Runtime Core 实现为“以 MCP 为中心的平台本体”
- 不要求所有内部核心对象都直接按 MCP 语义定义

### 7.5 skill 的定位

skill 在这里是外部使用体验或能力封装形式，不是 Runtime Core。

冻结结论：

- skill 可作为入口层或工具层的接入形式
- skill 不承担平台核心调度、本地状态中心、联邦核心注册逻辑

## 八、Adapter 的实现形态冻结

Adapter Layer 在 MVP 阶段建议优先采用：

- Runtime 进程内的 adapter 模块
- 对于历史桥接能力、协议转换复杂能力，可允许独立 bridge service

具体冻结如下：

| adapter 类型 | 推荐形态 |
|-------------|----------|
| Hermes Adapter | 优先 Runtime 内嵌模块 |
| OpenClaw Adapter | 优先 Runtime 内嵌模块 |
| Hermes Bridge Adapter | 允许独立 bridge service，再由 Runtime 接入 |
| MCP 类桥接 Adapter | 允许独立 bridge/service |

原则是：

- 平台核心语义尽量少跨进程
- 协议翻译复杂、历史包袱重的桥接能力允许独立部署

## 九、Install / Package 的实现形态冻结

Install / Package 在 MVP 阶段冻结为：

- CLI-first
- Runtime 内部 API 可调用
- 不依赖 Web UI 才能存在

也就是说：

- 先把安装能力做成真实可执行的命令与 API
- 后续再把它接到 Control Plane UI

## 十、Control Plane 的实现形态冻结

Control Plane 在 MVP 阶段不作为前置交付。

Phase 2+ 建议形态：

- 独立 Web 管理面
- 基于 Runtime API、query API、audit API 构建
- 与 Runtime 解耦部署

冻结原则：

- Control Plane 不能反向成为 Runtime 的前提
- Runtime 必须在没有 UI 时也能跑通、可查、可治理

## 十一、代码仓映射建议

为与当前执行计划 `docs/plans/implementation-plan.md` 中的 `ec_framework/` 模块树保持一致，当前冻结推荐优先采用**单仓多目录**形态，在同一代码仓中按语言和职责分层组织：

```text
ec_framework/
  runtime_go/
    cmd/
    internal/
      registry/
      discovery/
      lifecycle/
      health/
      tasks/
      handoff/
      resolver/
      governance/
      store/
      adapters/
      packages/
      observability/
    api/
    pkg/
  entry_ts/
    cli/
    http/
    normalization/
    identity/
    adapters/
  control_plane_ts/
    web/
    api_client/
    audit_ui/
    install_ui/
```

如后续需要再拆为多仓，也必须保持与该模块树一一映射，而不是改写层级语义。

## 十二、MVP 与 Phase 2+ 的形态演进

### MVP

- Go Runtime daemon
- HTTP API + CLI Entry
- Hermes / OpenClaw / Bridge adapter 基线
- CLI-first install
- 无完整 Web Control Plane

### Phase 2+

- 独立 Web Control Plane
- 更成熟的多节点与多组织治理
- 更强的 adapter bridge service 化能力
- 面向外部网站与服务的公开 API 层

## 十三、明确不选什么

当前冻结明确不选：

1. 不把 Runtime 做成单纯 CLI 命令集合。
2. 不把 skill 做成平台核心运行时本体。
3. 不把 MCP 做成平台内部唯一核心语义。
4. 不把完整 Dashboard 作为 MVP 前提。
5. 不把 Hermes 直接等同于平台本体。

## 十四、总结

当前实现形态冻结结论可以压缩成六句话：

- Runtime Core 用 Go，且是独立长期运行服务。
- Entry 用 HTTP API + CLI 双入口。
- Adapter 以内嵌模块优先，复杂桥接允许独立 service。
- Install 先做 CLI-first 与内部 API，不等 UI。
- Control Plane 后置为独立 Web 管理面。
- MCP、skill、bridge 都是接入形式，不是平台本体。
