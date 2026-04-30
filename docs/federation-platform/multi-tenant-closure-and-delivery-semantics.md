# 多租户闭环与投递语义

## 一、文档定位

本文档用于定义阶段二需要增强的 closure / delivery 语义范围。

当前 callback-only 闭环可以继续作为 baseline，但阶段二必须明确更强的投递规则。

## 二、当前可继承的基础

当前系统已经具备：

- callback 结果回流路径
- 终态幂等接受
- ownership return 语义

这些不需要在阶段二被推翻。

## 三、阶段二必须新增回答的问题

必须明确：

- 权威幂等键是什么
- retry contract 是什么
- duplicate callback 如何处理
- stale callback 如何处理
- orphan callback 如何处理
- 是否需要 inbox / outbox
- 是否需要 replay 机制

## 四、推荐的讨论顺序

建议按以下顺序收口：

1. 先固定 callback auth + idempotency
2. 再定义 retry / duplicate / stale / orphan 语义
3. 最后再判断是否需要更强事件骨干

## 五、结论

阶段二不应直接重写当前 closure 模型。

更合理的路径是：在保留当前 callback baseline 的前提下，逐层补强 delivery semantics。
