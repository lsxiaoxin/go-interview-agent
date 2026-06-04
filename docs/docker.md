# Docker 启动说明

Docker Compose 会启动三个服务：

- `chroma`：向量数据库，端口 `8000`。
- `backend`：Go HTTP 服务，端口 `8080`。
- `frontend`：Nginx 静态前端，端口 `5173`。

## 启动

复制环境变量模板：

```bash
cp .env.example .env
```

填写 `.env`：

```dotenv
OPENAI_API_KEY=your-api-key
OPENAI_MODEL=deepseek-v4-flash
OPENAI_BASE_URL=https://api.deepseek.com

ARK_API_KEY=your-ark-api-key
ARK_EMBEDDING_MODEL=ep-20260604165617-hwrkb
ARK_EMBEDDING_URL=https://ark.cn-beijing.volces.com/api/v3/embeddings/multimodal
```

如果需要更强推理能力，可以把 `OPENAI_MODEL` 改为 `deepseek-v4-pro`。

启动完整项目：

```bash
docker compose up --build
```

Dockerfile 默认使用 DaoCloud 镜像代理拉取基础镜像：

```text
docker.m.daocloud.io/library/golang:1.26.3-bookworm
docker.m.daocloud.io/library/debian:bookworm-slim
docker.m.daocloud.io/library/nginx:1.27-alpine
docker.m.daocloud.io/chromadb/chroma:1.5.3
```

后端镜像构建阶段会设置 `GOPROXY=https://goproxy.cn,direct`，避免 Go module 下载卡在默认代理。

Chroma 官方镜像不内置 `curl` / `wget` / `python`，项目里的 `docker/chroma/Dockerfile` 会基于 Chroma 镜像安装 `curl`，专门用于 Compose healthcheck。后端会等 Chroma 健康检查通过后再启动。

如果当前网络访问 Docker Hub 更快，可以切回官方镜像：

```bash
GO_IMAGE=golang:1.26.3-bookworm \
RUNTIME_IMAGE=debian:bookworm-slim \
NGINX_IMAGE=nginx:1.27-alpine \
CHROMA_IMAGE=chromadb/chroma:1.5.3 \
docker compose up --build
```

访问：

```text
前端：http://localhost:5173
后端：http://localhost:8080
Chroma：http://localhost:8000
```

如果本机端口已被占用，可以在 `.env` 覆盖宿主机端口：

```dotenv
FRONTEND_PORT=15173
BACKEND_PORT=18080
CHROMA_PORT=18000
```

端口修改后，前端页面左侧的 API 地址也要改成新的后端地址，例如 `http://localhost:18080`。

## 数据持久化

Compose 使用两个本地目录保存运行数据：

- `./data/uploads:/app/data/uploads`：上传和示例笔记。
- `./chroma-data:/data`：Chroma 持久化向量数据。

这两个宿主机目录可以在 `.env` 覆盖：

```dotenv
UPLOAD_DIR=./data/uploads
CHROMA_DATA_DIR=./chroma-data
```

停止容器不会删除这些数据：

```bash
docker compose down
```

如果需要清空向量库，可以停止服务后删除本地 `chroma-data` 目录。

## 常用命令

```bash
docker compose ps
docker compose logs -f
docker compose logs -f backend
docker compose down
docker compose up --build
```

也可以使用 Makefile：

```bash
make docker-up
make docker-logs
make docker-down
```

完整功能验证步骤见 [verification.md](./verification.md)。

## 故障排查

- `backend` 启动失败并提示缺少 key：检查 `.env` 里的 `OPENAI_API_KEY`、`OPENAI_MODEL`、`ARK_API_KEY`。
- 前端显示连接失败：确认 `http://localhost:8080/health` 可访问，且页面左侧 API 地址是 `http://localhost:8080`。
- `/ask` 返回模型或 embedding 错误：先运行 `go run ./cmd/model-check` 或查看 `docker compose logs -f backend`。
- Chroma 数据异常：停止服务后删除 `chroma-data`，再重新 `docker compose up --build`。
