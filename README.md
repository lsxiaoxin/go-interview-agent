# go-interview-agent

GoInterviewAgent 是一个用于学习 Agent、RAG 和 Eino 工程实践的 Go 后端面试知识库助手项目。

项目目标是基于本地 Markdown / TXT 面试笔记，完成一个最小可用的 RAG 闭环：读取笔记、切分文档、检索相关片段、组织 Prompt，并调用大模型生成适合面试表达的回答。

## 当前状态

项目处于初始化阶段，已包含：

- Go module 初始化
- Eino 相关依赖
- 最小大模型调用命令：`cmd/llm-test`
- 本地面试笔记样例：`data/uploads`
- Markdown / TXT 文档加载与切分模块：`internal/document`
- 项目学习计划：[plan.md](./plan.md)

## 计划功能

第一版优先实现命令行版本：

1. 读取本地 Markdown / TXT 笔记
2. 将笔记切分成多个 chunk
3. 使用简单关键词检索相关 chunk
4. 调用 Eino ChatModel 生成回答
5. 在 CLI 中输入问题并输出回答

后续再逐步扩展 HTTP API、文件上传、Embedding、向量检索、多轮对话和 Tool Calling。

## 技术栈

- Go
- CloudWeGo Eino
- OpenAI-compatible ChatModel
- Markdown / TXT
- 本地文件存储
- CLI

## 快速开始

确认依赖：

```bash
go mod tidy
```

配置 OpenAI-compatible 模型：

```bash
export OPENAI_API_KEY="你的 API Key"
export OPENAI_MODEL="你的模型名"
export OPENAI_BASE_URL="你的模型接口地址，可选"
```

先跑通一次大模型调用：

```bash
go run ./cmd/llm-test
```

也可以直接把问题作为命令行参数传入：

```bash
go run ./cmd/llm-test "请用一句话解释 Redis 主从复制"
```

当前已准备本地笔记样例：

```text
data/uploads/redis.md
data/uploads/mysql.md
data/uploads/golang.md
```

`internal/document` 模块可以读取单个 `.md/.txt` 文件，也可以读取整个目录，并按空行把内容切成适合后续检索的小块。

运行测试：

```bash
go test ./...
```

完整实现路线参考 [plan.md](./plan.md)。
