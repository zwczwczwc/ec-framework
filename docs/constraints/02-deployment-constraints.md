# 02-非功能性需求与部署约束冻结稿

## 一、文档定位

本文是 `ec-framework` 在进入正式开发前的非功能性需求与部署约束冻结稿，用于回答以下问题：

1. 系统在 MVP 阶段要满足什么级别的时效性与可用性。
2. Runtime、Entry、Adapter、Install 在部署上优先支持什么模式。
3. 扩容、多节点部署、Docker 化与未来对外开放服务需要提前冻结哪些约束。
4. 持久化、审计、恢复、观测、并发等底线是什么。

本文不定义核心业务语义，而是定义实现与运维边界。

## 二、依赖文档

本文依赖以下文档：

- `constraints/01-tech-stack.md`
- `design/02-entry-layer.md`
- `design/03-runtime-core.md`
- `design/04-adapter-layer.md`
- `design/05-package-install.md`
- `design/07-control-plane.md`
- `plans/implementation-plan.md`

## 三、冻结目标

本文要求做到：

- 开发前就明确系统不是“先写出来再看能不能部署”。
- 团队知道 MVP 优先支持什么部署形态。
- 团队知道哪些状态必须可持久化，哪些可以先内存实现。
- 团队知道未来对外开放服务时最少不踩哪些坑。

## 四、部署路线冻结

MVP 阶段建议部署优先级如下：

1. 单机开发模式
2. Docker Compose 部署模式
3. 多节点联邦部署模式
4. Phase 2+ 再预留 Kubernetes 支持

冻结结论：

- MVP 必须支持单机本地运行。
- MVP 必须支持 Docker 化部署。
- MVP 应支持多节点逻辑联邦，但不要求一开始就做完整 K8s 云原生编排。
- Phase 2+ 再考虑更复杂的自动伸缩与集群控制面。

## 五、运行时部署形态

### 5.1 Runtime Core

Runtime Core 在 MVP 阶段冻结为：

- 单主运行实例优先
- 长期运行 daemon / service
- 暴露内部 HTTP API
- 可容器化部署

MVP 阶段不要求：

- 多主一致性协议
- 自动 leader election
- 跨区域高可用

### 5.2 Entry Layer

Entry Layer 在 MVP 阶段冻结为：

- 可作为独立 API 进程存在
- 可通过 CLI 访问 Runtime
- 可与 Runtime 同机部署

### 5.3 Adapter Layer

Adapter 在 MVP 阶段冻结为：

- 能与 Runtime 同进程或同服务协同工作
- 对于历史 bridge / 特殊桥接能力，允许独立 bridge service
- 必须可容器化

### 5.4 Control Plane

Control Plane 在 MVP 阶段不是前置部署项。

Phase 2+ 冻结为：

- 独立 Web 服务
- 可单独部署
- 依赖 Runtime API，而不反向承载 Runtime 状态本体

## 六、Docker 与容器化要求

MVP 阶段必须支持：

1. Runtime Core 的 Docker 镜像构建
2. Entry / API 的 Docker 镜像构建
3. 最小 Docker Compose 启动方式
4. 可挂载配置与持久化目录
5. 容器日志可被统一采集

建议最小 Compose 结构至少包括：

- runtime
- entry-api
- state-store（如需要外部化）
- optional bridge service

冻结原则：

- Docker 支持不是附加项，而是 MVP 部署能力的一部分
- 但不要求 MVP 一开始就支持自动弹性扩容

## 七、时效性等级冻结

MVP 阶段建议按以下等级定义时效性：

| 类型 | 目标行为 | 冻结基线 |
|------|----------|----------|
| human 交互请求 | 快速确认受理，优先返回 `accepted` 或 `input-required` | 入口确认建议 ≤ 3s |
| 极短同步请求 | 可直接 `completed` | 同步完成建议 ≤ 10s |
| runtime 调度与状态推进 | 秒级到低十秒级内完成状态可见更新 | 状态推进建议 ≤ 5s 可见 |
| install / rollback | 允许更长时延，但必须过程可查询 | 单步执行超时建议 60s，整体流程可配置 |
| health probe | 固定周期，短超时失败即记录健康影响 | probe timeout 建议 3s，周期建议 10s |

冻结原则：

- 不追求所有请求同步完成
- 以“快速受理 + 可追踪异步完成”为主
- 不把长任务伪装成同步 API

## 八、Timeout 与失败策略冻结

### 8.1 Entry 请求

- 入口请求必须有明确超时上限
- 超时不等于任务失败，优先返回 `accepted` 或明确入口失败原因

### 8.2 Adapter 调用

- 每次 adapter 调用必须有 timeout
- timeout 必须映射为标准错误类型 `timeout`
- timeout 后必须记录可审计事件

### 8.3 Health Probe

- health probe 超时必须影响健康判定
- 不允许无限等待节点响应

### 8.4 Install / Rollback

- 安装和回滚必须有执行超时与回滚保护
- 不能无限 hanging 而无执行状态

## 九、状态持久化冻结

MVP 阶段至少以下对象必须可持久化或可重建查询：

- `NodeRecord`
- `RuntimeTask`
- `HandoffRecord`
- `TaskEvent`
- `GovernanceEvent`
- `InstallRecord`
- `RollbackRecord`

冻结原则：

- 不能把核心状态全放在纯内存中然后靠日志猜恢复
- 即使 MVP 不做复杂分布式一致性，也必须保证单实例重启后核心状态可恢复或可审计回查

## 十、State Store 要求

MVP 阶段建议：

- 支持单实例持久状态存储
- 支持基本索引查询
- 支持 task / node / handoff / install 关联查询

MVP 阶段冻结建议采用：

- **PostgreSQL 作为首选持久状态存储**
- 如本地开发极简模式需要，可允许提供 SQLite 兼容开发模式，但不得作为面向对外服务的默认生产基线

最小要求：

- 不能只用临时内存 map 作为最终实现
- 需要可容器化部署
- 需要支持基础恢复与审计查询

## 十一、扩容与多节点要求

### 11.1 MVP 阶段冻结

MVP 阶段优先目标不是自动横向扩容，而是：

- 逻辑上支持多节点联邦
- 部署上支持手动增加节点
- 运行时能识别多个节点并调度
- adapter 能桥接多个真实节点

### 11.2 Phase 2+ 预留

Phase 2+ 再考虑：

- Runtime 多副本
- bridge service 横向扩展
- queue / event bus 外部化
- leader election
- 高可用部署
- Kubernetes 调度与弹性扩容

冻结原则：

- MVP 先做“能多节点运行”
- 后续再做“能自动大规模扩容”

## 十二、对外开放服务约束

由于项目后期计划搭建对外网站并开放服务，因此 MVP 阶段就必须预留以下约束：

1. Runtime API 必须可服务化，而不是纯内部命令调用。
2. Entry 请求模型必须支持身份、限流、审计与 trace。
3. 异步任务模型必须从一开始就成立。
4. 安装、治理、高风险动作必须有审计链。
5. 控制面未来可以独立对接网站，而不需要重写 Runtime。

也就是说：

- MVP 可以不是完整开放平台
- 但不能把自己写成一个未来无法开放的内嵌脚本系统

## 十三、可观测性底线

MVP 阶段至少必须具备：

- 结构化日志
- trace_id 贯穿入口、运行时、adapter、install
- task 查询接口
- node health 查询接口
- install record 查询接口
- audit trail 查询能力

冻结原则：

- 无 Dashboard 时也必须能定位故障
- 日志必须是调试资产，不是事后补救物

## 十四、故障恢复与回滚要求

MVP 阶段至少必须支持：

- 节点失联后的健康降级
- 节点隔离后的新任务停止派发
- install 失败后的回滚
- 高风险治理动作的审计记录
- Runtime 重启后的核心状态恢复或可查询重建

MVP 不强制要求：

- 自动全局自愈
- 自动跨区域故障迁移
- 完整分布式事务

## 十五、安全与审计底线

MVP 阶段必须支持：

- 基础身份认证
- 请求级 trace 与 request id
- 高风险动作审批或预批准策略
- install / replace / isolate / force leave 的审计记录
- adapter credential 使用边界可追踪

冻结原则：

- 不追求一开始做完整企业级 IAM
- 但绝不能让高风险动作成为黑盒

## 十六、明确不选什么

当前冻结明确不选：

1. 不要求 MVP 直接支持 Kubernetes 原生弹性扩容。
2. 不要求 Runtime 一开始就支持多主一致性集群。
3. 不要求所有请求同步完成。
4. 不要求完整 Web Dashboard 才能运维。
5. 不要求先做外部门户网站再做 Runtime。

## 十七、总结

当前非功能与部署冻结结论可以压缩成七句话：

- MVP 必须支持单机与 Docker Compose。
- Runtime 是单主长期运行服务，不是一次性 CLI。
- 系统必须逻辑支持多节点，但不要求一开始就自动扩容。
- 异步任务模型必须从 MVP 就成立。
- 核心状态必须可持久化或可恢复查询。
- 无 Dashboard 也必须能定位故障与执行治理。
- 后期对外开放服务的能力必须从现在就预留，而不是未来重写。