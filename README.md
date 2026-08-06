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