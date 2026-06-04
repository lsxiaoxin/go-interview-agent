# go-interview-agent

GoInterviewAgent 是一个面向 Go 后端面试复习的轻量 Agent 知识库助手。项目支持导入 Markdown / TXT 面试笔记，后端将本地笔记检索封装成 `search_interview_notes` Tool，由模型判断是否查笔记，再生成适合面试表达的回答；前端提供独立的上传与问答工作台。

当前已经实现前后端分离：

- 后端：Go + Gin + CloudWeGo Eino
- 前端：独立 `front` 静态 SPA
- 接口：`GET /health`、`POST /upload`、`POST /ask`
- 知识库：本地 `data/uploads` Markdown / TXT 文件
- 检索：Chroma 持久化向量 Retriever，保留内存向量模式
- Agent：OpenAI-compatible Tool Calling ChatModel + `search_interview_notes`

## 功能

- 读取本地 Markdown / TXT 面试笔记
- 将笔记按段落切分为 chunks
- 使用 Embedding 将 chunks 转成向量
- 根据用户问题向量检索相关 chunks
- 将本地笔记检索封装为 Agent Tool
- 由模型判断是否需要调用 Tool
- 调用大模型生成适合面试表达的回答
- 返回回答引用来源 `sources`
- 支持 HTTP 上传笔记并立即加入当前进程内检索器
- 支持独立前端页面进行健康检查、文件上传、提问和来源展示

## 技术栈

后端：

- Go
- Gin
- CloudWeGo Eino
- OpenAI-compatible ChatModel
- Volcengine Ark multimodal Embedding
- Chroma vector database
- Eino Tool Calling
- Markdown / TXT
- 本地文件存储

前端：

- HTML
- CSS
- JavaScript ES Modules
- Node.js 内置测试框架
- Python 静态文件服务

## 项目结构

```text
go-interview-agent/
├── cmd/
│   ├── cli/               # CLI 问答入口
│   ├── model-check/       # 模型连通性检查命令
│   └── server/            # Gin 后端入口
├── data/
│   └── uploads/           # 本地笔记目录，保留 redis/mysql/golang 示例
├── docs/
│   └── plan.md            # 实现路线归档
├── front/
│   ├── index.html         # 前端页面
│   ├── styles.css         # 前端样式
│   ├── app.js             # 前端交互逻辑
│   ├── app.test.mjs       # 前端工具函数测试
│   ├── package.json       # 前端测试与服务脚本
│   └── README.md          # 前端使用说明
├── internal/
│   ├── agent/             # 轻量 Agent 和 search_interview_notes Tool
│   ├── document/          # 读取 .md/.txt，并切分成文档 chunks
│   ├── handler/           # HTTP handler
│   ├── knowledge/         # Chroma/内存向量检索器和关键词检索器
│   ├── llm/               # Eino ChatModel / Embedding 初始化
│   ├── rag/               # 固定 RAG 流程与问答结果类型
│   └── server/            # Gin router 与 CORS 注册
├── .env.example           # 环境变量模板
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

核心流程：

```text
data/uploads/*.md
-> internal/document 加载并切分
-> internal/llm 调用 Embedding 模型生成向量
-> internal/knowledge 写入 Chroma 并按向量相似度检索 top chunks
-> internal/agent 将检索能力封装为 search_interview_notes Tool
-> Tool Calling ChatModel 判断是否调用工具
-> internal/agent 基于工具结果生成最终回答
-> cmd/server 暴露 HTTP API
-> front 调用 API 完成上传和问答
```

## Agent 设计

当前 Agent 保持轻量，只包含一个工具：

```text
search_interview_notes(query)
```

设计取舍：

- 面试笔记、Go、Redis、MySQL、项目经历等问题要求模型先调用 Tool。
- 普通寒暄或非面试知识问题可以不调用 Tool，直接回答。
- 最多执行一轮工具调用，避免复杂 Agent Loop。
- 不做长期记忆、多轮对话记忆、聊天历史持久化和流式输出，重点展示 RAG 能力如何封装成 Tool。

## 快速开始

1. 整理 Go 依赖：

```bash
go mod tidy
```

2. 配置模型：

可以直接导出环境变量，也可以参考 `.env.example` 创建本地 `.env`。项目不会自动读取 `.env`，使用前需要在当前 shell 加载：

```bash
cp .env.example .env
set -a
source .env
set +a
```

直接导出环境变量：

```bash
export OPENAI_API_KEY="你的 API Key"
export OPENAI_MODEL="你的模型名"
export OPENAI_BASE_URL="你的模型接口地址，可选"

export ARK_API_KEY="你的火山方舟 API Key"
```

Embedding 默认使用火山方舟 endpoint：

```text
https://ark.cn-beijing.volces.com/api/v3/embeddings/multimodal
```

默认模型：

```text
ep-20260604165617-hwrkb
```

也可以覆盖：

```bash
export ARK_EMBEDDING_MODEL="你的火山方舟 Embedding 模型"
export ARK_EMBEDDING_URL="你的火山方舟 Embedding endpoint"
```

如果你已经设置的是 `APR_API_KEY`，项目也会兼容读取。

3. 启动 Chroma：

```bash
docker run -d --rm --name go-interview-chroma \
  -v ./chroma-data:/data \
  -p 8000:8000 \
  chromadb/chroma:1.5.3
```

后端默认连接：

```bash
export CHROMA_URL="http://localhost:8000"
export CHROMA_COLLECTION="go_interview_agent"
```

`CHROMA_URL` 和 `CHROMA_COLLECTION` 都可以不设置，以上是默认值。

4. 检查 ChatModel 和 Ark Embedding 是否能正常调用：

```bash
go run ./cmd/model-check
```

5. 启动后端：

```bash
go run ./cmd/server -addr :8080 -data data/uploads -top-k 3
```

默认使用 Chroma 持久化向量检索。只想临时使用内存向量检索时：

```bash
go run ./cmd/server -addr :8080 -data data/uploads -top-k 3 -retriever memory
```

6. 启动前端：

```bash
cd front
npm run serve
```

浏览器访问：

```text
http://localhost:5173
```

前端默认连接：

```text
http://localhost:8080
```

如果后端地址不同，可以在前端页面左侧的 API 地址输入框中修改。

## CLI 问答

也可以直接使用命令行版本：

```bash
go run ./cmd/cli
```

默认读取：

```text
data/uploads
```

指定笔记目录和检索数量：

```bash
go run ./cmd/cli -data data/uploads -top-k 3
```

## HTTP API

健康检查：

```bash
curl http://localhost:8080/health
```

上传 Markdown / TXT 文件：

```bash
curl -X POST http://localhost:8080/upload \
  -F 'file=@data/uploads/redis.md'
```

提问：

```bash
curl -X POST http://localhost:8080/ask \
  -H 'Content-Type: application/json' \
  -d '{"question":"Redis 主从复制怎么回答？"}'
```

`/ask` 响应格式：

```json
{
  "answer": "模型生成的面试回答",
  "sources": [
    {
      "id": "data/uploads/redis.md#chunk-1",
      "source": "data/uploads/redis.md",
      "score": 1,
      "preview": "检索片段预览"
    }
  ]
}
```

## 测试

### 后端自动化测试

运行全部 Go 测试：

```bash
GOCACHE=/tmp/go-build-cache go test ./...
```

如果本机 Go build cache 可写，也可以直接运行 `go test ./...`。

### Chroma 集成测试

先启动 Chroma。临时测试建议把数据放到 `/tmp`，避免污染项目目录：

```bash
docker run -d --rm --name go-interview-chroma \
  -v /tmp/go-interview-chroma-data:/data \
  -p 8000:8000 \
  chromadb/chroma:1.5.3
```

确认 Chroma 可访问：

```bash
curl http://localhost:8000/api/v2/heartbeat
```

运行 Chroma Retriever 集成测试：

```bash
CHROMA_INTEGRATION=1 CHROMA_URL=http://localhost:8000 \
GOCACHE=/tmp/go-build-cache go test ./internal/knowledge
```

这个测试会创建临时 collection，验证向量写入、查询、按 source 替换文档，以及 `sources[].source` 元数据回填。

### 后端 HTTP 冒烟测试

需要先配置模型环境变量：

```bash
export OPENAI_API_KEY="your API key"
export OPENAI_MODEL="your model name"
export ARK_API_KEY="your Ark API key"
```

启动后端：

```bash
CHROMA_URL=http://localhost:8000 \
GOCACHE=/tmp/go-build-cache go run ./cmd/server -addr :8080 -data data/uploads -top-k 3
```

另开一个终端测试健康检查：

```bash
curl http://localhost:8080/health
```

预期返回：

```json
{"status":"ok"}
```

测试问答：

```bash
curl -X POST http://localhost:8080/ask \
  -H 'Content-Type: application/json' \
  -d '{"question":"Redis 主从复制怎么回答？"}'
```

预期结果：

- `answer` 返回面试回答
- `sources` 至少包含 `data/uploads/redis.md`
- `sources[].source` 不应为 `unknown`

### 前端测试

```bash
cd front
npm test
node --check app.js
```

### 停止测试服务

后端和前端都可以在对应终端用 `Ctrl+C` 停止。

停止 Chroma：

```bash
docker stop go-interview-chroma
```

已验证的联调流程：

- `GET /health` 返回 `{"status":"ok"}`
- `OPTIONS /ask` 返回 204，并带 CORS 响应头
- `POST /upload` 可上传 `.md` / `.txt` 并返回 chunks 数量
- `POST /ask` 返回 answer 和 sources
- 前端静态页面、JS、CSS 均可通过 `http://localhost:5173` 访问

## 示例笔记

当前已准备本地笔记样例：

```text
data/uploads/redis.md
data/uploads/mysql.md
data/uploads/golang.md
```

示例问题：

```text
Redis 主从复制怎么回答？
```

预期结果：

- answer 围绕全量同步、增量同步、断线重连、replication id 和 offset 等内容回答
- sources 至少包含 `data/uploads/redis.md`

## 常见问题

如果缺少模型配置，CLI 或后端会提示配置环境变量：

```bash
export OPENAI_API_KEY="your API key"
export OPENAI_MODEL="your model name"
export ARK_API_KEY="your Ark API key"
```

如果前端显示连接失败，先确认后端已经启动，并检查页面左侧 API 地址是否指向后端地址。

如果上传文件失败，确认文件后缀是 `.md` 或 `.txt`。

默认向量索引保存在 Chroma 中。服务启动时会读取 `data/uploads`，只对新增或内容变化的 chunk 重新 embedding；上传文件成功后会按 source 更新 Chroma 中对应 chunks。

如果没有启动 Chroma，后端默认会启动失败。可以先启动 Chroma，或在后端启动参数中使用 `-retriever memory`。

完整实现路线参考 [docs/plan.md](./docs/plan.md)。
