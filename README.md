# go-interview-agent

GoInterviewAgent 是一个用于学习 Agent、RAG 和 Eino 工程实践的 Go 后端面试知识库助手项目。

项目目标是基于本地 Markdown / TXT 面试笔记，完成一个最小可用的 RAG 闭环：读取笔记、切分文档、检索相关片段、组织 Prompt，并调用大模型生成适合面试表达的回答。

## 当前状态

项目处于初始化阶段，已包含：

- Go module 初始化
- Eino 相关依赖
- 模型连通性检查命令：`cmd/model-check`
- 本地面试笔记样例：`data/uploads`
- Markdown / TXT 文档加载与切分模块：`internal/document`
- 简单关键词检索器：`internal/knowledge`
- Eino ChatModel 初始化模块：`internal/llm`
- RAG 问答服务：`internal/rag`
- 命令行问答入口：`cmd/cli`
- Gin 后端入口：`cmd/server`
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

## 项目结构

当前先围绕本地文件和关键词检索组织代码，后续再扩展 HTTP 上传、向量检索和更完整的 Agent。

```text
go-interview-agent/
├── cmd/
│   ├── cli/               # 正式 CLI：加载笔记，检索 chunks，调用大模型回答
│   ├── model-check/       # 可选命令：检查 Eino ChatModel 是否能调用大模型
│   └── server/            # Gin 后端：提供 /health、/upload 和 /ask
├── data/
│   └── uploads/           # 本地笔记目录，先模拟“上传后的文件”
├── internal/
│   ├── document/          # 读取 .md/.txt，并切分成 []*schema.Document
│   ├── handler/           # HTTP handler，只处理请求和响应
│   ├── knowledge/         # SimpleRetriever：本地关键词检索 top chunks
│   ├── llm/               # 统一封装 Eino ChatModel 初始化
│   ├── rag/               # 检索 chunks，组装 Prompt，并调用大模型
│   └── server/            # Gin router 注册
├── plan.md
├── go.mod
└── README.md
```

第一版代码流向：

```text
data/uploads/*.md
-> internal/document 加载并切分
-> internal/knowledge 按关键词检索 top 3 chunks
-> internal/rag 组装问题和检索结果
-> internal/llm 调用 Eino ChatModel
-> cmd/cli 提供命令行交互
```

现阶段暂不引入向量数据库、HTTP 上传接口、多轮对话或 Agent Tool Calling。

## 快速开始

1. 整理依赖：

```bash
go mod tidy
```

2. 配置 OpenAI-compatible 模型：

```bash
export OPENAI_API_KEY="你的 API Key"
export OPENAI_MODEL="你的模型名"
export OPENAI_BASE_URL="你的模型接口地址，可选"
```

3. 检查大模型是否能正常调用：

```bash
go run ./cmd/model-check
```

4. 运行 CLI 问答：

```bash
go run ./cmd/cli
```

默认会读取本地笔记目录：

```text
data/uploads
```

也可以指定笔记目录和检索数量：

```bash
go run ./cmd/cli -data data/uploads -top-k 3
```

5. 运行 Gin 后端：

```bash
go run ./cmd/server -addr :8080 -data data/uploads -top-k 3
```

后端当前提供三个接口：

```bash
curl http://localhost:8080/health
```

```bash
curl -X POST http://localhost:8080/upload \
  -F 'file=@data/uploads/redis.md'
```

```bash
curl -X POST http://localhost:8080/ask \
  -H 'Content-Type: application/json' \
  -d '{"question":"Redis 主从复制怎么回答？"}'
```

如果缺少必要配置，CLI 或后端会提示需要执行类似下面的命令：

```bash
export OPENAI_API_KEY="your API key"
export OPENAI_MODEL="your model name"
```

## 真实运行验收

确认环境变量配置完成后，可以用样例笔记做一次验收。

问题：

```bash
go run ./cmd/cli
```

然后输入：

```text
Redis 主从复制怎么回答？
```

预期结果：

- answer 应围绕全量同步、增量同步、断线重连、replication id 和 offset 等内容回答。
- sources 至少应包含 `data/uploads/redis.md`。
- 如果笔记目录不存在，可以用 `-data` 指定目录；如果目录里没有 `.md/.txt` 文件，CLI 会提示放入 Markdown/TXT 笔记。

当前已准备本地笔记样例：

```text
data/uploads/redis.md
data/uploads/mysql.md
data/uploads/golang.md
```

`internal/document` 模块可以读取单个 `.md/.txt` 文件，也可以读取整个目录，并按空行把内容切成适合后续检索的小块。

`internal/knowledge` 模块提供了一个最简单的关键词 Retriever：输入用户问题，按关键词命中数量给 chunk 打分，默认返回分数最高的前 3 个文档。

`internal/rag` 模块负责把 Retriever 找到的 chunks 和用户问题组装成 Prompt，再交给 Eino ChatModel 生成回答。

`cmd/server` 会在启动时读取 `data/uploads`，构建关键词 Retriever 和 RAG 服务，然后通过 Gin 暴露 HTTP API。上传接口支持 `.md` 和 `.txt` 文件，会保存到本地笔记目录并立即加入当前进程内的关键词检索器。

运行测试：

```bash
go test ./...
```

完整实现路线参考 [plan.md](./plan.md)。
