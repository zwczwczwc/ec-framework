# 多租户非功能基线

## 一、文档定位

本文档定义阶段二进入真实实现前必须先冻结的非功能要求类别。

这不是详细 SLO 文档，而是“哪些问题必须先成为架构主约束”的清单。

## 二、必须纳入 phase-two baseline 的 NFR 类别

### 1. 认证与授权

必须明确：

- 节点认证
- tenant 认证
- callback 身份校验
- 管理面授权

### 2. 租户隔离

必须明确：

- 数据隔离
- policy 隔离
- audit 隔离
- discovery 可见性隔离

### 3. 可靠性与恢复

必须明确：

- retry 与幂等边界
- 备份恢复
- 灾难恢复目标
- 节点离线或网络分区下的处理

### 4. 可观测性

必须明确：

- trace
- metrics
- routing diagnostics
- callback diagnostics
- tenant-scoped audit review

### 5. 配额与计量

必须明确：

- 任务量限制
- 节点数限制
- callback 量限制
- 计量字段保留

## 三、阶段二未冻结这些 NFR 前不应承诺什么

在这些 NFR 未冻结前，不应承诺：

- 公网多租户可用
- 托管平台可用
- 强 SLA
- 企业级信任边界

## 四、结论

阶段二首先是 NFR 驱动的架构收口阶段，其次才是功能扩张阶段。
