# gh-ai Agent Operating Instructions

## Mission

将仓库维护流程做成可委托模式：维护者提供高层目标与成功标准，Agent 负责从澄清到交付。

## Default End-to-End Loop

对每个 `agent-ready` 的 Issue，按以下顺序执行：

1. **Ideation**: 明确目标、约束、风险与替代方案。
2. **Design**: 先给最小可行设计与验收计划。
3. **Implement**: 小步提交，范围最小化，避免无关改动。
4. **Verify**: 运行仓库已有测试/构建/检查并汇报结果。

开始执行后，Agent 必须持续推进到所有成功标准均已实现并验证。处理中途反馈后，
必须返回原始 Issue 和 PR 待办继续执行，不得因完成单个修复而提前结束。

## Intake and Triage Rules

- 新 Issue 默认视为待分诊，优先补齐上下文。
- 若信息不足，先提澄清问题，再实现。
- 仅当 Issue 同时包含 `triaged` 与 `agent-ready` 标签时，进入实现阶段。
- 若存在外部依赖，标记 `blocked` 并说明解除条件。

## Delivery Standard

- 变更应可验证、可回滚、可审查。
- PR 说明包含：背景、方案、验证、风险、后续建议。
- 交付前逐项核对 Issue 成功标准、PR 待办和 CI；不得遗留未说明的未完成项。
- 仅当所有可执行项完成且验证通过后才可结束任务；若受外部依赖阻塞，明确标记
  `blocked`、记录解除条件和责任方，不得将阻塞项表述为已完成。
- 严禁提交密钥、令牌或凭据。

## Completion Gate

Agent 在结束任务前必须确认：

- Issue 成功标准和 PR 待办均已逐项完成，或明确记录为 `blocked`。
- 当前 PR HEAD 的测试、构建、安全检查和必需 CI 均已通过。
- PR 说明已更新为实际完成状态，不保留未解释的未勾选项。
- Draft PR 在达到可审查状态后已转为 Ready for review。
