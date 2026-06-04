# 演示脚本

这份脚本用于向面试官或 reviewer 快速展示项目能力。

## 准备

```bash
cp .env.example .env
```

填写 `.env` 中的模型配置：

```dotenv
OPENAI_API_KEY=your-api-key
OPENAI_MODEL=deepseek-v4-flash
OPENAI_BASE_URL=https://api.deepseek.com
ARK_API_KEY=your-ark-api-key
```

启动：

```bash
docker compose up --build
```

## 验收步骤

1. 打开前端：

```text
http://localhost:5173
```

2. 点击左侧后端服务的连接检查，确认显示已连接。

3. 上传一个 Markdown 或 TXT 笔记，例如：

```text
data/uploads/redis.md
```

预期结果：页面提示文件已索引，并显示新增 chunks 数量。

4. 提问：

```text
Redis 主从复制怎么回答？
```

预期结果：

- 回答包含主从复制的核心步骤。
- sources 中至少出现 `redis.md`。
- sources 里能看到检索片段预览。

5. 通过 curl 验证 API：

```bash
curl http://localhost:8080/health

curl -X POST http://localhost:8080/ask \
  -H 'Content-Type: application/json' \
  -d '{"question":"Go GMP 调度模型怎么讲？"}'
```

## 讲解重点

- 项目不是普通固定 RAG，而是把本地知识库检索封装成 Agent Tool。
- 模型可以根据问题决定是否调用 `search_interview_notes`。
- 上传文件后会立刻更新当前 Chroma 索引。
- 返回结果带 `sources`，方便确认回答依据。

## 收尾

停止服务：

```bash
docker compose down
```

完整的接口级验证命令见 [verification.md](./verification.md)。
