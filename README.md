# gh-ai

`gh-ai` 是一个用 Go 编写的 GitHub CLI 扩展，用于提升仓库的 Agentic 开发闭环能力。

## 功能

- `gh-ai init`：初始化仓库的 Agentic Loop 基础配置（`/.agentic-loop.yml`）。
- `gh-ai eval`：评估仓库 Agentic Ready 程度并输出改进建议。

## 本地开发

```bash
go test ./...
go build -o gh-ai ./cmd/gh-ai
```

## 使用示例

```bash
./gh-ai init --path .
./gh-ai eval --path .
```

输出示例：

```text
$ gh ai init --path .
initialized: .agentic-loop.yml
next: run `gh ai eval --path .` to inspect readiness

$ gh ai eval --path .
agentic readiness score: 100/100
- go.mod found
- README.md found
- .agentic-loop.yml found
- tests found
- CI workflows found
```

## 安装

发布版本包含 macOS、Linux 和 Windows 的预编译二进制文件。安装最新版本：

```bash
gh extension install chenxizhang/gh-ai
```

之后通过 GitHub CLI 调用：

```bash
gh ai init --path .
gh ai eval --path .
```

## Agentic 维护工作流（反馈闭环）

目标：你只提供高层目标与验收标准，Agent 负责从需求澄清到实现与验证。

1. 任何人通过 Issue 模板提交需求/反馈。
2. 自动工作流将 Issue 标记为 `needs-triage` 并引导补充信息。
3. Agent 在 Issue 下先澄清问题与边界（如信息不足会追问）。
4. 你完成分诊并打上 `triaged` + `agent-ready` 标签。
5. Agent 开始端到端执行：`ideation -> design -> implement -> verify`。
6. CI 自动校验格式、构建与测试，PR 通过后再合并。

### 贡献方式

本仓库采用 Issue-first、Agent 驱动的维护方式，不接收外部 Pull Request。
请使用 Issue 模板提交目标、成功标准、范围和上下文；维护者完成分诊并添加
`triaged` 与 `agent-ready` 后，Agent 才会开始执行。

### 推荐标签语义

- `needs-triage`: 新需求待分诊
- `needs-info`: 关键信息不足
- `triaged`: 已完成分诊
- `agent-ready`: 允许 Agent 开始执行
- `blocked`: 外部依赖阻塞