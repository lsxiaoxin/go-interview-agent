# 架构说明

GoInterviewAgent 是一个面向 Go 后端面试复习的轻量 Agent + RAG 项目。它把本地 Markdown / TXT 面试笔记索引到 Chroma，再把检索能力封装成模型可调用的 `search_interview_notes` Tool。

## 模块划分

- 前端：`front` 是独立静态 SPA，负责健康检查、文件上传、提问和来源展示。
- HTTP 层：`cmd/server` 启动 Gin 服务，注册 `/health`、`/upload`、`/ask`。
- 文档层：`internal/document` 读取 `.md` / `.txt`，按段落切分成 chunks。
- 检索层：`internal/knowledge` 提供 Chroma 持久化向量检索器，并保留内存向量检索器。
- 模型层：`internal/llm` 从环境变量初始化 OpenAI-compatible ChatModel 和 Ark Embedding。
- Agent 层：`internal/agent` 把检索器封装为 `search_interview_notes` Tool，让模型决定是否查笔记。

## 核心流程

```text
data/uploads/*.md|*.txt
-> document.LoadDir / document.LoadFile
-> chunks
-> Ark Embedding
-> Chroma collection
-> POST /ask
-> Agent Tool Calling
-> search_interview_notes(query)
-> retrieved chunks
-> final answer + sources
```

## 请求路径

- `GET /health`：确认后端服务可访问。
- `POST /upload`：保存上传文件，切分 chunks，并按 source 替换 Chroma 中对应文档。
- `POST /ask`：把用户问题交给 Agent，由模型判断是否调用检索工具，并返回回答和引用来源。

## 设计边界

- Agent 当前最多执行一轮工具调用，避免复杂循环。
- 不保存聊天历史，也不做长期记忆。
- 不做流式输出，接口返回完整回答。
- Docker 默认使用 Chroma；开发调试时可以通过 `-retriever memory` 切换到内存检索。
