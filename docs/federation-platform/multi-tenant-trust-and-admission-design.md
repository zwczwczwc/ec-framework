# 多租户信任与准入设计

## 一、文档定位

本文档用于明确阶段二必须先回答的 trust / identity / admission 问题。

它不直接实现认证系统，而是定义必须先做出的架构决策。

## 二、必须回答的身份问题

至少要明确：

- tenant 如何标识
- node 如何标识
- credential 归属给谁
- callback 调用方如何证明身份
- 谁可以注册节点
- 谁可以查看 discovery 结果
- 谁可以发起 dispatch

## 三、admission 的角色提升

阶段二中 admission 不能再只是附属能力。

它应至少承担：

- 新节点接入审批
- 信任状态持久化
- 对 discovery / routing 的资格约束
- 被撤销或异常节点的限制入口

## 四、policy 与 discovery / dispatch 的关系

必须明确：

- policy 是否直接影响候选可见性
- policy 是否只影响 dispatch，还是同时影响 discovery
- 被限制节点是否完全不可见，还是可见但不可路由

## 五、推荐的前置决策清单

进入阶段二前，应形成明确决策：

1. `company` 是否继续等于 tenant
2. admission 审批结果如何影响 discovery
3. callback 身份校验采用何种机制
4. 节点撤销或降级如何影响现有任务

## 六、结论

如果这些问题没有形成书面决策，就不应进入真正的多租户实现阶段。
