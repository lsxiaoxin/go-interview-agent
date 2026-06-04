# GoInterviewAgent Frontend

`front` 是 GoInterviewAgent 的独立前端应用，与 Go 后端分离部署。它通过 HTTP API 调用后端，默认连接 `http://localhost:8080`。

## 功能

- 检查后端 `/health` 状态
- 配置并保存 API 地址
- 上传 Markdown / TXT 笔记到 `/upload`
- 向 `/ask` 提交面试问题
- 展示模型回答和引用来源
- 支持常用问题快捷填入
- 支持复制回答

## 文件结构

```text
front/
├── index.html       # 页面结构
├── styles.css       # 页面样式
├── app.js           # API 调用和交互逻辑
├── app.test.mjs     # 前端工具函数测试
├── package.json     # 测试和静态服务脚本
└── README.md
```

## 启动

先启动后端：

```bash
cd ..
go run ./cmd/server -addr :8080 -data data/uploads -top-k 3
```

再启动前端：

```bash
cd front
npm run serve
```

访问：

```text
http://localhost:5173
```

如果后端不是 `http://localhost:8080`，在页面左侧修改 API 地址。

## 测试

```bash
npm test
node --check app.js
```

## API 契约

健康检查：

```http
GET /health
```

上传文件：

```http
POST /upload
Content-Type: multipart/form-data
```

提问：

```http
POST /ask
Content-Type: application/json
```

请求体：

```json
{
  "question": "Redis 主从复制怎么回答？"
}
```

响应体：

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
