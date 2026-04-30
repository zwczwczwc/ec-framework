# 05-Department Package与安装系统

## 一、文档定位

本文定义 `ec-framework` 中 Department Package 与安装系统的产品设计，说明系统如何把部门模板、技能包、策略包、适配器包等资产组织成可安装、可校验、可升级、可回滚的产品能力。

本文是产品实现文档，不是生态标准文档。它不重新定义 `Department Template`、`Package Manifest`、`Installation Contract` 的标准语义，而是说明 `ec-framework` 如何把这些标准资产变成实际可用的安装产品能力。

## 二、依赖标准文档

本文依赖以下标准文档：

- `standards/01-core-model.md`
- `standards/05-orchestration-governance.md`
- `standards/07-capabilities-install.md`
- `standards/08-observability-security.md`

同时依赖以下产品文档：

- `design/03-runtime-core.md`
- `design/04-adapter-layer.md`

## 三、产品目标

Department Package 与安装系统的目标不是做一个单纯的“文件导入器”，而是做一个真正可治理的资产装配系统。

其产品目标包括：

1. 让模板和技能资产具备标准安装入口。
2. 让安装过程可校验、可审计、可回滚。
3. 让部门级装配和节点级装配能被区分处理。
4. 让资产层与运行时实体层保持清晰边界。

## 四、核心概念与边界

### 4.1 Department Package 是什么

在产品层中，`Department Package` 指一类围绕部门组织意图进行封装的可安装资产包。

它通常包含：

- Department Template
- Department Skills
- 默认策略配置
- 推荐角色组合
- 安装说明与校验规则

### 4.2 Department Package 不是什么

它不是：

- 正在运行中的部门实例
- 正在运行中的 Agent 集群
- 运行时节点注册对象
- 控制台页面本身

这条边界很重要，因为模板和包属于“资产层”，而不是“运行时实体层”。

## 五、安装系统的职责边界

### 5.1 安装系统负责什么

安装系统负责：

- 解析包清单
- 校验兼容性与依赖
- 生成安装计划
- 执行安装动作
- 记录安装结果
- 支持升级与回滚

### 5.2 安装系统不负责什么

安装系统不负责：

- 替代 Runtime 执行持续任务协同
- 替代 Entry 层处理外部输入
- 替代 Control Plane 完成所有审批交互
- 把包安装结果自动等同于运行时健康成功

安装成功只代表“资产装配成功”，不自动代表“系统运行成功”。

## 六、产品内部模块设计

建议安装系统至少拆分以下模块：

1. Package Registry
2. Package Resolver
3. Compatibility Validator
4. Installation Planner
5. Installation Executor
6. Rollback Manager
7. Installation Audit Log

## 七、核心模块说明

### 7.1 Package Registry

`Package Registry` 负责保存可安装包的索引与元信息。

它至少应支持：

- 按包 ID 查询
- 按版本查询
- 按包类型查询
- 按目标环境筛选

### 7.2 Package Resolver

`Package Resolver` 负责解析待安装包及其依赖关系。

它需要回答：

- 要安装的主包是什么
- 它依赖哪些包
- 哪些依赖必须安装
- 哪些依赖已满足
- 是否存在版本冲突

### 7.3 Compatibility Validator

`Compatibility Validator` 负责校验包是否适配当前环境。

至少检查：

- `ec-standards` 版本范围
- `ec-framework` 版本范围
- 目标类型匹配
- 必要扩展点是否存在
- 必要 Adapter 是否可用

### 7.4 Installation Planner

`Installation Planner` 把解析与校验结果转化为执行计划。

计划中至少应包含：

- 安装目标
- 安装顺序
- 预检查项
- 变更项
- 后检查项
- 可能的回滚点

### 7.5 Installation Executor

`Installation Executor` 负责实际执行安装步骤。

它执行的是产品内部受控动作，而不是无约束脚本黑盒。

建议支持以下动作类型：

- register_template
- register_skill_pack
- attach_policy
- bind_adapter
- materialize_department
- update_runtime_config

### 7.6 Rollback Manager

`Rollback Manager` 负责在安装失败或升级失败时恢复到上一个安全状态。

它至少应支持：

- 回滚执行前快照
- 回滚依赖链
- 部分成功时的补偿动作
- 回滚后的重新校验

### 7.7 Installation Audit Log

`Installation Audit Log` 负责完整记录安装行为。

至少记录：

- 谁发起安装
- 安装了什么
- 装到哪里
- 使用了哪个版本
- 审批结果如何
- 执行结果如何
- 回滚是否发生

## 八、Department Package 的产品结构建议

一个产品级 Department Package 建议至少包含：

1. `package_manifest`
2. `department_template`
3. `skill_pack_refs`
4. `policy_defaults`
5. `install_contract`
6. `validation_rules`
7. `rollback_hints`

这能让包既可被机器处理，也可被治理层解释。

## 九、安装目标分类

安装系统必须明确区分安装目标，不应把所有安装动作混成一种。

建议至少区分：

### 9.1 安装到 Department

用于生成或更新某类部门结构与角色组织方式。

### 9.2 安装到 Agent

用于附加技能、行为规则或个体能力。

### 9.3 安装到 Node

用于安装节点适配能力、桥接能力或节点侧运行支持组件。

### 9.4 安装到 Runtime

用于注册全局能力包、策略包或运行时插件。

### 9.5 安装到 Control Plane

用于后期安装治理视图、管理工具或控制面插件。

## 十、部门模板的实例化流程

Department Package 不应直接等于运行中的部门实例。

正确路径应是：

1. 解析模板资产
2. 校验目标环境
3. 生成部门实例化计划
4. 注册模板与依赖技能
5. 在 Runtime / Config 层生成部门配置实体
6. 由 Runtime 再逐步把相关角色和节点关系落地

这样可以避免模板直接污染运行时实体语义。

## 十一、审批与治理要求

因为安装动作可能影响能力边界、节点行为、组织结构与策略配置，所以安装系统必须与治理钩子联动。

至少应支持：

- 高风险包安装需审批
- 破坏性升级需二次确认
- 涉及权限策略改动需治理审阅
- 涉及节点适配能力变更需可回滚

这也是为什么安装系统虽然不是控制面 UI，但从一开始就必须有治理接口。

## 十二、开发级安装对象与状态表

为了让安装系统可以直接进入实现，MVP 阶段应冻结以下对象与状态表。

### 12.1 InstallPlan 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `install_id` | 安装计划唯一标识 | 是 |
| `package_id` | 目标包标识 | 是 |
| `package_version` | 目标包版本 | 是 |
| `target_scope` | 安装目标范围，如 department / node / runtime | 是 |
| `target_id` | 目标实例标识 | 否 |
| `requested_by` | 发起主体 | 是 |
| `approval_context` | 审批上下文 | 否 |
| `resolved_dependencies` | 依赖解析结果 | 否 |
| `planned_actions` | 计划动作序列 | 是 |
| `rollback_points` | 可回滚点 | 否 |
| `created_at` | 计划创建时间 | 是 |

### 12.2 InstallRecord 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `install_id` | 安装执行唯一标识 | 是 |
| `plan_id` | 对应安装计划 | 是 |
| `execution_state` | 当前执行状态 | 是 |
| `started_at` | 开始时间 | 否 |
| `finished_at` | 结束时间 | 否 |
| `executed_actions` | 已执行动作列表 | 否 |
| `failure_reason` | 失败摘要 | 否 |
| `rollback_record_id` | 关联回滚记录 | 否 |

### 12.3 RollbackRecord 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `rollback_id` | 回滚记录唯一标识 | 是 |
| `install_id` | 关联安装执行 | 是 |
| `rollback_scope` | 回滚范围 | 是 |
| `rollback_actions` | 回滚动作序列 | 是 |
| `rollback_state` | 当前回滚状态 | 是 |
| `started_at` | 回滚开始时间 | 否 |
| `finished_at` | 回滚完成时间 | 否 |
| `result_summary` | 回滚结果摘要 | 否 |

### 12.4 安装执行状态迁移表

| 当前状态 | 允许迁移到 |
|----------|------------|
| `planned` | `awaiting-approval` / `executing` / `rejected` |
| `awaiting-approval` | `executing` / `rejected` / `cancelled` |
| `executing` | `completed` / `failed` / `rolling-back` |
| `rolling-back` | `rolled-back` / `rollback-failed` |
| `completed` | 无 |
| `rejected` | 无 |
| `cancelled` | 无 |
| `failed` | 无 |
| `rolled-back` | 无 |
| `rollback-failed` | 无 |

### 12.5 安装动作类型表

MVP 阶段建议显式支持以下动作类型：

- `register_template`
- `register_skill_pack`
- `attach_policy`
- `bind_adapter`
- `materialize_department`
- `update_runtime_config`
- `remove_binding`
- `restore_snapshot`

不得把所有安装动作都抽象成不可审计的“执行脚本”。

## 十三、MVP 范围

MVP 阶段建议优先实现：

1. Department Package 清单解析
2. 基础兼容性校验
3. 基础依赖解析
4. 基础安装计划生成
5. 基础执行与审计记录
6. 基础回滚能力

MVP 不要求：

- 完整市场化包分发平台
- 复杂图形包管理界面
- 全自动风险分级审批体验

这些可以在后续控制面中增强。

## 十四、与 Runtime 和 Adapter 的关系

### 14.1 与 Runtime 的关系

安装系统负责把资产装入可运行配置或注册状态，Runtime 负责让这些配置真正参与运行。

因此安装成功后，通常还需要 Runtime：

- 重新装载能力
- 更新候选角色
- 更新节点能力映射
- 触发必要的生命周期动作

### 14.2 与 Adapter 的关系

某些包可能依赖特定 Adapter，例如 Hermes Adapter 或 OpenClaw Adapter。

安装系统应能检查：

- 必要适配器是否存在
- 版本是否兼容
- 适配器能力点是否满足要求

## 十五、与控制面的关系

安装系统不等于控制面，但控制面未来会成为安装系统的重要操作界面。

必须再次强调：

- 控制面不是 MVP 前提。
- 安装系统是 MVP 可先具备 CLI / API 级能力的部分。
- Phase 2+ 再把它包装成完整的 Dashboard / 管理平台体验。

## 十六、总结

Department Package 与安装系统的本质是：

- 它管理资产，不直接管理运行中的主体。
- 它负责装配，不直接等于运行成功。
- 它必须可校验、可审计、可回滚。

如果说 Runtime Core 是“让联邦跑起来”，那安装系统就是“让联邦能稳定被装起来、升级起来、治理起来”。
