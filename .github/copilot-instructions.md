# gh-ai Agent Operating Instructions

## Mission

将仓库维护流程做成可委托模式：维护者提供高层目标与成功标准，Agent 负责从澄清到交付。

## Default End-to-End Loop

对每个 `agent-ready` 的 Issue，按以下顺序执行：

1. **Ideation**: 明确目标、约束、风险与替代方案。
2. **Design**: 先给最小可行设计与验收计划。
3. **Implement**: 小步提交，范围最小化，避免无关改动。
4. **Verify**: 运行仓库已有测试/构建/检查并汇报结果。

## Intake and Triage Rules

- 新 Issue 默认视为待分诊，优先补齐上下文。
- 若信息不足，先提澄清问题，再实现。
- 仅当 Issue 同时包含 `triaged` 与 `agent-ready` 标签时，进入实现阶段。
- 若存在外部依赖，标记 `blocked` 并说明解除条件。

## Delivery Standard

- 变更应可验证、可回滚、可审查。
- PR 说明包含：背景、方案、验证、风险、后续建议。
- 严禁提交密钥、令牌或凭据。
