# go-interview-agent

GoInterviewAgent 是一个面向 Go 后端面试复习的 RAG 知识库助手。项目支持导入 Markdown / TXT 面试笔记，后端完成文档切分、向量检索、Prompt 组织和大模型调用，前端提供独立的上传与问答工作台。

当前已经实现前后端分离：

- 后端：Go + Gin + CloudWeGo Eino
- 前端：独立 `front` 静态 SPA
- 接口：`GET /health`、`POST /upload`、`POST /ask`
- 知识库：本地 `data/uploads` Markdown / TXT 文件
- 检索：内存向量 Retriever
- 回答：OpenAI-compatible ChatModel

## 功能

- 读取本地 Markdown / TXT 面试笔记
- 将笔记按段落切分为 chunks
- 使用 Embedding 将 chunks 转成向量
- 根据用户问题向量检索相关 chunks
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
│   └── uploads/           # 本地笔记目录
├── front/
│   ├── index.html         # 前端页面
│   ├── styles.css         # 前端样式
│   ├── app.js             # 前端交互逻辑
│   ├── app.test.mjs       # 前端工具函数测试
│   ├── package.json       # 前端测试与服务脚本
│   └── README.md          # 前端使用说明
├── internal/
│   ├── document/          # 读取 .md/.txt，并切分成文档 chunks
│   ├── handler/           # HTTP handler
│   ├── knowledge/         # 内存向量检索器和关键词检索器
│   ├── llm/               # Eino ChatModel / Embedding 初始化
│   ├── rag/               # RAG 问答流程
│   └── server/            # Gin router 与 CORS 注册
├── plan.md
├── go.mod
├── go.sum
└── README.md
```

核心流程：

```text
data/uploads/*.md
-> internal/document 加载并切分
-> internal/llm 调用 Embedding 模型生成向量
-> internal/knowledge 按余弦相似度检索 top chunks
-> internal/rag 组装问题和检索结果
-> internal/llm 调用大模型
-> cmd/server 暴露 HTTP API
-> front 调用 API 完成上传和问答
```

## 快速开始

1. 整理 Go 依赖：

```bash
go mod tidy
```

2. 配置模型：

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

3. 检查 ChatModel 和 Ark Embedding 是否能正常调用：

```bash
go run ./cmd/model-check
```

4. 启动后端：

```bash
go run ./cmd/server -addr :8080 -data data/uploads -top-k 3
```

5. 启动前端：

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

运行后端测试：

```bash
go test ./...
```

运行前端测试：

```bash
cd front
npm test
node --check app.js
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

当前向量索引只保存在内存中。服务启动时会从 `data/uploads` 重新构建索引；上传文件成功后会立即更新当前进程内索引。

完整实现路线参考 [plan.md](./plan.md)。
