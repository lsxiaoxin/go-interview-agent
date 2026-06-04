# GoInterviewAgent 学习计划

> 使用 Eino 做一个 Go 后端面试知识库助手。  
> 我是以学习 Agent / RAG / Eino 工程实践为目的，希望通过 vibecoding 在 Codex 中快速跑通一个最小可用项目，再逐步扩展。

---

## 0. 项目一句话目标

基于 **Go + Eino** 实现一个面向 Go 后端面试复习的知识库助手：支持导入 Markdown / TXT 面试笔记，用户输入问题后，系统自动检索相关笔记片段，并调用大模型生成适合面试说出口的回答。

项目名建议：

```text
GoInterviewAgent
```

最小闭环：

```text
本地笔记文件
→ 文档切分
→ 简单检索
→ 拼接 Prompt
→ 调用大模型
→ 输出面试回答
```

第一版不要一上来做复杂 Agent，也不要急着接向量数据库。先做一个能跑通的 RAG 小项目。

---

## 1. 学习目标

完成这个项目后，我希望理解以下内容：

1. Eino 是如何调用大模型的。
2. RAG 的基本流程是什么。
3. 文档为什么要切分成 chunk。
4. Retriever 的输入和输出分别是什么。
5. 如何把“用户问题 + 检索资料”组织成 Prompt。
6. 如何把一个简单 AI Demo 做成后端项目。
7. 后续如何从固定 RAG 流程升级到 Agent Tool Calling。

---

## 2. 项目范围控制

### 第一版只做这些

```text
1. 读取本地 Markdown / TXT 笔记
2. 将笔记切分成多个 chunk
3. 用简单关键词方式检索相关 chunk
4. 调用 Eino ChatModel 生成回答
5. 命令行输入问题并输出回答
```

### 第二版再做这些

```text
1. 接入 Gin / Hertz
2. 支持 POST /upload 上传笔记
3. 支持 POST /ask 提问
4. 返回 answer + sources
5. 保存 chunk 到本地 JSON 文件
```

### 第三版再考虑这些

```text
1. Embedding
2. 向量检索
3. Milvus / Elasticsearch / VikingDB
4. 多轮对话
5. 流式输出
6. 将检索封装成 Tool
7. 使用 Eino ADK 做更完整的 Agent
```

---

## 3. 技术栈

第一版：

```text
Go
Eino
Eino OpenAI-compatible ChatModel
Markdown / TXT
本地文件存储
简单关键词 Retriever
CLI 命令行交互
```

第二版：

```text
Go
Eino
Gin 或 Hertz
本地 uploads 目录
chunks.json
REST API
```

后续增强：

```text
Embedding
Vector Store
Milvus / Elasticsearch / VikingDB
Tool Calling
Agent Loop
Streaming
```

---

## 4. 推荐项目结构

```text
go-interview-agent/
├── cmd/
│   └── cli/
│       └── main.go              # 第一版命令行入口
├── internal/
│   ├── config/
│   │   └── config.go            # 读取环境变量和配置
│   ├── document/
│   │   ├── loader.go            # 读取 Markdown / TXT 文件
│   │   └── splitter.go          # 文档切分逻辑
│   ├── knowledge/
│   │   ├── store.go             # 保存和管理文档 chunk
│   │   └── retriever.go         # 简单关键词检索器
│   ├── llm/
│   │   └── model.go             # 初始化 Eino ChatModel
│   └── rag/
│       └── service.go           # RAG 核心问答流程
├── data/
│   ├── uploads/
│   │   ├── redis.md
│   │   ├── mysql.md
│   │   └── golang.md
│   └── chunks.json              # 第二版再加入
├── go.mod
├── go.sum
└── README.md
```

第二版加入：

```text
├── cmd/
│   └── server/
│       └── main.go              # HTTP 服务入口
├── internal/
│   └── handler/
│       ├── upload.go            # 上传笔记接口
│       └── ask.go               # 提问接口
```

---

## 5. 核心概念解释

### 5.1 ChatModel

ChatModel 是大模型客户端。

可以理解成：

```text
ChatModel = OpenAI / DeepSeek / 豆包 / Ollama 等模型的统一调用入口
```

它负责接收 messages，然后返回模型回答。

---

### 5.2 Document

Document 是知识库里的一个文档片段。

比如原始笔记：

```text
Redis 主从复制分为全量同步和增量同步……
Redis 哨兵机制用于高可用……
Redis Cluster 使用 16384 个 slot……
```

切分后变成：

```text
Document 1: Redis 主从复制……
Document 2: Redis 哨兵机制……
Document 3: Redis Cluster……
```

每个 Document 至少包含：

```text
ID
Content
MetaData
```

---

### 5.3 Retriever

Retriever 是检索器。

输入：

```text
用户问题
```

输出：

```text
最相关的几个 Document
```

比如用户问：

```text
Redis 主从复制怎么回答？
```

Retriever 应该返回包含“主从复制、全量同步、增量同步”的笔记片段。

---

### 5.4 Prompt

Prompt 是给大模型看的任务说明。

本项目的 Prompt 应该强约束模型：

```text
你是 Go 后端面试教练。
请根据参考资料回答问题。
不要胡编。
输出面试版回答、小白解释、面试追问。
```

---

### 5.5 RAG

RAG = Retrieval-Augmented Generation，检索增强生成。

本项目里的 RAG 流程：

```text
用户问题
→ Retriever 检索相关笔记
→ 拼接参考资料
→ ChatModel 生成回答
```

核心代码思想：

```text
docs := retriever.Retrieve(question)
answer := chatModel.Generate(question + docs)
```

---

## 6. 第一阶段：最小 CLI 版本

### 6.1 阶段目标

先做一个不带 HTTP、不带前端、不带数据库的命令行程序。

验收标准：

```text
运行 go run ./cmd/cli
输入：Redis 主从复制怎么回答？
程序能从 data/uploads/redis.md 中找到相关资料
然后调用大模型生成面试回答
```

---

### 6.2 初始化项目

```bash
mkdir go-interview-agent
cd go-interview-agent

go mod init go-interview-agent

go get github.com/cloudwego/eino@latest
go get github.com/cloudwego/eino-ext/components/model/openai@latest
```

注意：具体 package 路径以当前 Eino 官方文档和 eino-ext 仓库为准。如果 Codex 生成的 import 路径编译不过，需要先查官方示例再修正。

---

### 6.3 配置环境变量

使用 OpenAI-compatible API。

```bash
export OPENAI_API_KEY="你的 API Key"
export OPENAI_MODEL="你的模型名"
export OPENAI_BASE_URL="你的模型接口地址，可选"
```

如果使用的是 DeepSeek / 豆包 / 其他兼容 OpenAI 协议的服务，需要确认它们的 base_url、model 名称和鉴权方式。

---

### 6.4 准备测试笔记

创建：

```text
data/uploads/redis.md
```

内容示例：

```markdown
# Redis 主从复制

Redis 主从复制分为全量同步和增量同步。

从库第一次连接主库时，会发送同步请求。主库生成 RDB 快照并发送给从库，同时把期间新增的写命令缓存起来。从库加载 RDB 后，主库再把缓存的增量命令发送给从库。

后续主从之间建立长连接，主库收到写命令后会同步给从库。如果短暂断线，从库重连时会携带 replication id 和 offset，请求部分同步。如果主库复制积压缓冲区里还有对应数据，就走增量同步，否则重新全量同步。

# Redis 哨兵机制

Sentinel 会周期性监控 master、replica 和其他 Sentinel。单个 Sentinel 认为 master 不可达时，会标记主观下线；达到 quorum 后，会形成客观下线。随后 Sentinel 之间选举 leader，由 leader 选择合适的 replica 提升为新 master。

# Redis Cluster

Redis Cluster 将 key 空间划分为 16384 个 hash slot，每个 master 负责一部分 slot。客户端根据 key 计算 CRC16 后对 16384 取模，得到对应 slot，再路由到负责该 slot 的节点。
```

---

### 6.5 实现 document loader

文件：

```text
internal/document/loader.go
```

职责：

```text
读取 Markdown / TXT 文件内容
返回字符串或 Document 列表
```

学习要求：

```text
先不要引入复杂 Markdown parser。
直接 os.ReadFile 即可。
```

---

### 6.6 实现 splitter

文件：

```text
internal/document/splitter.go
```

职责：

```text
把长文档切成多个 chunk
```

第一版切分规则：

```text
1. 按空行分段
2. 每个 chunk 尽量控制在 300 ~ 800 字
3. 太短的段落可以合并
4. 每个 chunk 记录 source 文件路径
```

验收标准：

```text
redis.md 可以被切成 3 个左右的 chunk
每个 chunk 能打印出 ID、Content、source
```

---

### 6.7 实现 SimpleRetriever

文件：

```text
internal/knowledge/retriever.go
```

职责：

```text
根据用户问题，从所有 chunks 中找最相关的几个
```

第一版使用简单关键词匹配：

```text
1. 将 query 切成关键词
2. 遍历所有 chunk
3. 如果 chunk 包含关键词，就加分
4. 按分数排序
5. 返回 top 3
```

注意：

```text
第一版不追求效果完美。
重点是理解 Retriever 的输入输出。
```

验收标准：

```text
输入：Redis 主从复制怎么回答？
返回的 top chunk 应该包含“Redis 主从复制分为全量同步和增量同步”
```

---

### 6.8 实现 LLM model 初始化

文件：

```text
internal/llm/model.go
```

职责：

```text
根据环境变量初始化 Eino ChatModel
```

需要支持：

```text
OPENAI_API_KEY
OPENAI_MODEL
OPENAI_BASE_URL，可选
```

验收标准：

```text
单独写一个小 main 测试：
输入“请用一句话解释 Redis 主从复制”
模型能正常返回回答
```

---

### 6.9 实现 RAG Service

文件：

```text
internal/rag/service.go
```

职责：

```text
封装完整问答流程
```

核心流程：

```text
Ask(question):
    docs = retriever.Retrieve(question)
    context = buildContext(docs)
    prompt = buildPrompt(question, context)
    answer = chatModel.Generate(prompt)
    return answer
```

Prompt 模板建议：

```text
你是一个 Go 后端面试教练。
请根据【参考资料】回答用户问题。

要求：
1. 先给出一段可以直接在面试中说出口的回答。
2. 再用小白能听懂的话解释。
3. 最后给出 3 个面试官可能追问的问题。
4. 如果参考资料里没有相关内容，请明确说“我的笔记里没有找到依据”，不要胡编。
5. 回答要适合大二学生理解，但表达要接近面试标准。

【参考资料】
{context}

【用户问题】
{question}
```

验收标准：

```text
输入：Redis 主从复制怎么回答？
输出包含：
1. 面试版回答
2. 小白解释
3. 可能追问
```

---

### 6.10 实现 CLI 入口

文件：

```text
cmd/cli/main.go
```

职责：

```text
1. 加载 data/uploads 目录下所有 md/txt 文件
2. 切分为 chunks
3. 初始化 Retriever
4. 初始化 ChatModel
5. 循环读取用户输入
6. 输出回答
```

CLI 交互示例：

```text
请输入面试问题：Redis 主从复制怎么回答？

AI 回答：
面试版回答：...

小白解释：...

面试追问：
1. ...
2. ...
3. ...
```

---

## 7. 第二阶段：HTTP 后端版本

### 7.1 阶段目标

将 CLI Demo 改造成后端服务。

新增接口：

```text
POST /upload
POST /ask
GET /health
```

---

### 7.2 POST /upload

功能：上传 Markdown / TXT 笔记。

请求：

```text
multipart/form-data
file: redis.md
```

处理流程：

```text
1. 接收文件
2. 校验后缀，只允许 .md / .txt
3. 保存到 data/uploads/
4. 读取文件
5. 切分 chunks
6. 加入 knowledge store
7. 返回上传结果
```

响应示例：

```json
{
  "message": "upload success",
  "filename": "redis.md",
  "chunks": 3
}
```

---

### 7.3 POST /ask

功能：用户提问，返回面试回答。

请求：

```json
{
  "question": "Redis 主从复制怎么回答？"
}
```

响应：

```json
{
  "answer": "...",
  "sources": [
    {
      "id": "redis.md#chunk-1",
      "source": "data/uploads/redis.md",
      "preview": "Redis 主从复制分为全量同步和增量同步..."
    }
  ]
}
```

---

### 7.4 GET /health

响应：

```json
{
  "status": "ok"
}
```

---

### 7.5 第二阶段验收标准

```text
1. 能启动 HTTP 服务
2. 能上传 redis.md
3. 能调用 /ask 提问
4. 能返回 answer
5. 能返回 sources
6. 重启服务后，至少可以从 data/uploads 重新加载已有笔记
```

---

## 8. 第三阶段：项目增强方向

### 8.1 增强一：持久化 chunks

当前问题：

```text
服务重启后需要重新读取和切分所有文件
```

升级方案：

```text
将 chunks 保存到 data/chunks.json
启动时优先加载 chunks.json
```

---

### 8.2 增强二：向量检索（已实现内存版）

当前问题：

```text
简单关键词检索无法理解语义
```

例如：

```text
问题：从库第一次同步流程是什么？
笔记：主从复制分为全量同步和增量同步
```

关键词可能不完全匹配，但语义相关。

升级方案：

```text
1. 使用 Embedding 模型将 chunk 转成向量
2. 用户问题也转成向量
3. 计算相似度
4. 返回 topK chunks
```

学习顺序：

```text
先做内存向量检索（已完成）
再接 Milvus / Elasticsearch / VikingDB
```

当前实现：

```text
启动时使用火山方舟 Ark multimodal embeddings 将 chunks 转成向量
提问时将用户问题转成向量
使用余弦相似度返回 topK chunks
上传新笔记后立即更新当前进程内向量索引
```

---

### 8.3 增强三：流式输出

当前问题：

```text
用户要等完整回答生成后才能看到结果
```

升级方案：

```text
使用 ChatModel Stream 能力
后端通过 SSE 或 WebSocket 返回流式内容
```

---

### 8.4 增强四：多轮对话

当前问题：

```text
每次提问都是独立的
```

升级方案：

```text
保存最近 N 轮 messages
让模型理解上下文
```

注意：

```text
不能无限保存上下文，否则 token 会越来越大
```

---

### 8.5 增强五：升级成 Agent Tool

当前项目第一版是固定 RAG 流程：

```text
每次都先检索，再回答
```

后续可以把检索能力封装成工具：

```text
Tool Name: search_interview_notes
Tool Description: 根据用户问题检索 Go 后端面试笔记
```

Agent 流程：

```text
用户提问
→ 模型判断是否需要查笔记
→ 调用 search_interview_notes
→ 拿到资料
→ 生成回答
```

这是从 RAG 应用走向 Agent 的关键一步。

---

## 9. 给 Codex 的 vibecoding 指令

在 Codex 中可以使用下面这段作为项目总提示词。

```text
我要用 Go + Eino 做一个 Go 后端面试知识库助手，项目名 GoInterviewAgent。
我是以学习 Agent / RAG / Eino 工程实践为目的，不追求一次性做成大而全的项目。

请你按照 plan.md 分阶段实现，先做第一阶段 CLI 最小可运行版本。

第一阶段目标：
1. 读取 data/uploads 下的 md/txt 笔记。
2. 将笔记按段落切分为 chunks。
3. 实现一个简单关键词 SimpleRetriever。
4. 使用 Eino ChatModel 调用大模型。
5. 实现 RAG Service：先检索相关 chunks，再将 chunks 和用户问题拼接成 prompt，最后生成面试回答。
6. 实现 cmd/cli/main.go，支持命令行循环提问。

要求：
1. 每次只完成一个小步骤，不要一次性生成过多代码。
2. 每完成一步，请解释这一层代码在 RAG 流程中的作用。
3. 代码要尽量简单，适合 Go 后端初学者理解。
4. 不要一开始接向量数据库、前端、多 Agent 或复杂工作流。
5. 如果 Eino 的 import 路径或 API 编译失败，请优先根据官方文档和 eino-ext 示例修正。
6. 所有配置通过环境变量读取，例如 OPENAI_API_KEY、OPENAI_MODEL、OPENAI_BASE_URL。
7. 每个模块都要有清晰注释，方便我学习。
8. 第一版跑通后，再继续实现 HTTP 版本。
```

---

## 10. 推荐开发顺序

### Step 1：创建项目结构

```text
目标：先把目录建好，不写复杂逻辑。
```

### Step 2：跑通 ChatModel

```text
目标：Go 程序能调用一次大模型。
```

### Step 3：加载本地笔记

```text
目标：读取 data/uploads/redis.md 并打印内容。
```

### Step 4：切分笔记

```text
目标：把 redis.md 切成多个 chunk 并打印。
```

### Step 5：实现 SimpleRetriever

```text
目标：输入问题后能返回 top 3 相关 chunk。
```

### Step 6：实现 RAG Service

```text
目标：检索 chunk + 生成 Prompt + 调用模型回答。
```

### Step 7：实现 CLI

```text
目标：命令行连续提问。
```

### Step 8：补 README

```text
目标：写清楚项目用途、启动方式、学习收获。
```

### Step 9：实现 HTTP API

```text
目标：支持 /upload 和 /ask。
```

---

## 11. README 需要包含的内容

```text
1. 项目介绍
2. 为什么做这个项目
3. RAG 流程图
4. 技术栈
5. 项目结构
6. 快速开始
7. 环境变量说明
8. 示例笔记
9. 示例提问
10. 后续规划
```

RAG 流程图可以写成 Mermaid：

```mermaid
flowchart TD
    A[用户上传面试笔记] --> B[Document Loader 读取文件]
    B --> C[Splitter 切分为 chunks]
    C --> D[Knowledge Store 保存 chunks]
    E[用户输入面试问题] --> F[Retriever 检索相关 chunks]
    D --> F
    F --> G[构造 Prompt]
    G --> H[Eino ChatModel 调用大模型]
    H --> I[输出面试版回答]
```

---

## 12. 面试版项目描述

项目名称：

```text
GoInterviewAgent | Go 后端面试知识库助手
```

项目介绍：

```text
基于 Go + Eino 实现面向 Go 后端面试复习的 RAG 知识库助手，支持 Markdown / TXT 笔记导入、文档切分、知识检索、Prompt 编排和大模型回答生成，可根据个人笔记生成面试级回答、小白解释和面试追问。
```

技术栈：

```text
Go / Eino / Gin / RAG / Retriever / ChatModel / Prompt Engineering / Markdown / REST API
```

项目难点：

```text
1. 文档切分：将长篇 Markdown 面试笔记切分为合适大小的 chunk，避免上下文过长导致回答质量下降。
2. 检索增强：实现 Retriever 检索模块，根据用户问题召回相关笔记片段，降低大模型幻觉。
3. Prompt 编排：设计面试回答模板，约束模型输出“面试版回答 + 小白解释 + 高频追问”。
4. 架构解耦：将 ChatModel、Retriever、Document Loader、RAG Service 分层，方便后续替换为向量检索或 Agent Tool。
```

---

## 13. 学习时不要踩的坑

### 坑 1：一开始就做完整 Agent

不要一上来做：

```text
多 Agent
自动规划
工具调用
前端页面
向量数据库
长期记忆
```

先跑通 RAG。

---

### 坑 2：一开始就接向量数据库

Milvus / Elasticsearch / VikingDB 都会增加环境复杂度。

第一版关键词检索足够学习 RAG 主流程。

---

### 坑 3：Prompt 太随便

不要只写：

```text
请回答用户问题
```

要明确告诉模型：

```text
身份是什么
依据是什么
输出格式是什么
不知道时怎么办
面向谁回答
```

---

### 坑 4：让模型裸答

本项目重点是 RAG。

所以回答必须基于检索资料，而不是让模型凭空回答。

---

### 坑 5：代码一次生成太多

用 Codex 时要让它分步骤改。

每一步只做一个模块，并要求它解释代码。

---

## 14. 最终验收清单

第一阶段完成标准：

```text
[ ] go run ./cmd/cli 可以启动
[ ] 能读取 data/uploads/redis.md
[ ] 能切分出 chunks
[ ] 能根据问题检索 top 3 chunks
[ ] 能调用 Eino ChatModel
[ ] 能输出面试版回答
[ ] 回答包含“小白解释”和“面试追问”
```

第二阶段完成标准：

```text
[ ] HTTP 服务可以启动
[ ] GET /health 返回 ok
[ ] POST /upload 可以上传 md/txt
[ ] POST /ask 可以提问
[ ] /ask 返回 answer 和 sources
[ ] 重启后可以重新加载已有笔记
```

第三阶段增强标准：

```text
[ ] 支持 chunks.json 持久化
[x] 支持 Embedding
[x] 支持向量检索
[ ] 支持流式输出
[ ] 支持多轮对话
[ ] 检索能力被封装成 Tool
```

---

## 15. 参考资料

- Eino 官方文档：https://www.cloudwego.io/docs/eino/
- Eino GitHub：https://github.com/cloudwego/eino
- Eino Ext GitHub：https://github.com/cloudwego/eino-ext
- Eino Examples：https://github.com/cloudwego/eino-examples
- Retriever Guide：https://www.cloudwego.io/docs/eino/core_modules/components/retriever_guide/
