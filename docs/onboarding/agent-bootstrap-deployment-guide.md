# Agent 自动部署与启动指引

> **环境安装与部署请优先参考 [README.md](../../README.md)**（Tier 1 Quickstart 或 Tier 2 Stable Self-Host）。本文档面向自动化 Agent/运维助手，补充进程级启动顺序与失败分类策略。

## 一、文档定位

本文档面向负责“把框架真正启动起来”的自动化 Agent 或运维助手。

它解决的是 bootstrap / deployment 问题，不解决节点加入联邦契约细节。

## 二、目标结果

执行完成后，目标状态应为：

- PostgreSQL 可用
- Runtime 可启动
- Runtime API 可访问
- 至少一个节点进程已启动
- callback 回流地址配置完成
- 基础健康检查通过

## 三、必须准备的输入

自动化部署前，调用方至少要提供：

- Runtime 监听地址
- PostgreSQL 连接信息
- 目标 adapter 类型
- adapter endpoint / token / secret
- 节点对外可访问地址
- callback base URL

如果这些输入缺失，部署流程不应假装成功。

## 四、推荐启动顺序

按 README.md 对应 Tier 执行：

- **Tier 1 (Quickstart)**：直接 `source deploy/env-examples/quickstart.env && cd ec_framework/runtime_go && go run ./cmd/ecd`，无需 PostgreSQL
- **Tier 2 (Stable Self-Host)**：按 README.md 中的 [Tier 2 步骤](../../README.md#tier-2-stable-self-hostpostgresql-模式) 操作

无论哪种模式，Runtime 启动后的验证与节点接入流程相同：

1. 验证 `GET /health`
2. 启动目标节点或其宿主进程
3. 验证节点可被 Runtime 访问
4. 进入节点 join / discovery 验证

## 五、Runtime 启动要求

参考 README.md 对应的 Tier 配置文件：

- Tier 1: `deploy/env-examples/quickstart.env`（`RUNTIME_STORE_BACKEND=memory`）
- Tier 2: `deploy/env-examples/stable-selfhost.env`（`RUNTIME_STORE_BACKEND=postgres`，需配置 `POSTGRES_DSN`）

如果目标 adapter 依赖额外凭据，也应在启动前完成注入。

## 六、节点启动要求

自动化 Agent 在启动节点前，应先确认：

- 节点具备稳定 `node_id`
- 节点知道自身 callback 目标地址
- 节点暴露或可包装出 adapter contract 所需能力
- 节点启动后可接收任务或健康探测

## 七、启动后最小验证

至少执行：

- `GET /health`
- `GET /nodes`
- 节点健康探测或 adapter reachability 检查

只有这些都成功后，才应进入“自动加入联邦”阶段。

## 八、失败时的处理原则

自动化部署失败时，应明确报告失败位置，而不是笼统返回启动失败。

至少区分：

- PostgreSQL 不可用
- Runtime 启动失败
- Runtime API 不可达
- adapter 配置错误
- 节点进程未启动成功
- callback URL 配置错误

## 九、与核心文档的边界

本文档只负责补充自动化运维细节（启动顺序、失败分类）。完整的环境安装与部署流程见 [README.md Tier 1 / Tier 2](../../README.md)。

节点如何声明元数据、如何被 discovery 返回、如何满足 callback payload 契约，应交给[《Agent 自动接入联邦系统指引》](./agent-federation-onboarding-guide.md)处理。
