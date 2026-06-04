# 验证清单

这份文档用于在本地或 Docker 环境中确认项目功能完整可用。

## 自动化测试

```bash
make test
```

等价于：

```bash
GOCACHE=/tmp/go-build-cache go test ./...
cd front && npm test
node --check front/app.js
```

## Docker 启动验证

推荐先复制环境变量模板并填写模型配置：

```bash
cp .env.example .env
```

至少填写：

```dotenv
OPENAI_API_KEY=your-api-key
OPENAI_MODEL=deepseek-v4-flash
OPENAI_BASE_URL=https://api.deepseek.com
ARK_API_KEY=your-ark-api-key
```

启动：

```bash
docker compose up -d --build
```

查看服务状态：

```bash
docker compose ps
```

预期状态：

- `chroma` 为 `healthy`。
- `backend` 为 `Up`。
- `frontend` 为 `Up`。

## 端口占用时的临时验证

如果本机 `8000` 已被其他 Chroma 占用，可以只改宿主机端口：

```bash
CHROMA_PORT=18000 docker compose up -d --build
```

如果想避免污染项目目录，可以使用临时数据目录：

```bash
UPLOAD_DIR=/tmp/go-interview-agent-uploads \
CHROMA_DATA_DIR=/tmp/go-interview-agent-chroma \
CHROMA_PORT=18000 \
CHROMA_COLLECTION=go_interview_agent_smoke \
docker compose up -d --build
```

临时 `UPLOAD_DIR` 启动前需要放入至少一个 `.md` 或 `.txt` 笔记文件，否则后端会因为没有可加载笔记而退出。

## HTTP 验证

Chroma：

```bash
curl http://localhost:8000/api/v2/heartbeat
```

如果使用了 `CHROMA_PORT=18000`：

```bash
curl http://localhost:18000/api/v2/heartbeat
```

后端健康检查：

```bash
curl http://localhost:8080/health
```

预期返回：

```json
{"status":"ok"}
```

前端页面：

```bash
curl http://localhost:5173
```

预期 HTML 中包含 `GoInterviewAgent`。

上传文件：

```bash
curl -X POST http://localhost:8080/upload \
  -F 'file=@docs/demo.md'
```

预期返回：

```json
{"message":"upload success","filename":"demo.md","chunks":5}
```

问答：

```bash
curl -X POST http://localhost:8080/ask \
  -H 'Content-Type: application/json' \
  -d '{"question":"Redis 主从复制怎么回答？"}'
```

预期结果：

- `answer` 非空。
- `sources` 非空。
- `sources[].source` 包含相关笔记，例如 `data/uploads/redis.md`。

验证上传后立即入库：

```bash
curl -X POST http://localhost:8080/ask \
  -H 'Content-Type: application/json' \
  -d '{"question":"演示脚本用于向谁快速展示项目能力？"}'
```

预期 `sources` 至少包含 `data/uploads/demo.md`。
