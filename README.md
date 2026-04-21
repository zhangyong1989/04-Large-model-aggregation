# 🚀 LLM Gateway — 大模型聚合网关

[English](./README_EN.md) | [日本語](./README_JA.md) | [Deutsch](./README_DE.md)

> 企业级大语言模型统一接入与智能路由网关，支持 OpenAI、Anthropic、Google Gemini、Azure OpenAI、DeepSeek、Ollama 等多家供应商，提供智能路由、成本管控、计费统计、内容审核、语义缓存等核心能力。

---

## ✨ 核心特性

- 🔀 **多供应商统一接入** — 一套 OpenAI 兼容 API，后端透明路由到 6+ 供应商
- 🧠 **智能路由引擎** — 支持 cost-first / quality-first / balanced / latency-first 多种策略
- 💰 **成本管控 & 计费** — 实时预算管控、用量追踪、月度计费报表
- 🔄 **自动故障转移** — Fallback 链 + 健康检查 + 指数退避，保障 SLA
- 🛡️ **内容安全过滤** — 关键词 + 正则规则，拦截敏感信息泄露
- 🗄️ **语义缓存** — 基于 pgvector 的向量相似度缓存，降低重复请求成本
- 🔐 **RBAC 权限管理** — JWT 认证 + 四级角色（super_admin / admin / operator / viewer）
- 📊 **Prometheus 监控** — 请求延迟、Token 用量、供应商成功率等核心指标
- 🔔 **告警 & Webhook** — 阈值告警 + Webhook 通知（HMAC 签名）
- 🧪 **A/B 实验框架** — 模型对比实验，加权随机分流
- 📝 **审计日志** — 完整操作审计追踪
- 🖥️ **管理后台** — Vue 3 + Element Plus 全功能后台界面
- 🐳 **K8s 就绪** — Helm Chart + HPA + Prometheus ServiceMonitor

## 📐 架构概览

```
┌─────────────────────────────────────────────┐
│                 客户端 / SDK                  │
└────────────────────┬────────────────────────┘
                     │ OpenAI 兼容 API
┌────────────────────▼────────────────────────┐
│              API Gateway (Gin)               │
│  认证 · 限流 · 日志 · Prometheus 指标         │
├──────────────────────────────────────────────┤
│            智能路由引擎 (Router)               │
│  策略选择 · 健康检查 · Fallback · A/B 实验     │
├──────────────────────────────────────────────┤
│           Provider 适配层 (Adapter)           │
│  OpenAI · Anthropic · Google · Azure ·       │
│  DeepSeek · Ollama (本地)                     │
├──────────────────────────────────────────────┤
│              基础设施层                        │
│  PostgreSQL · Redis · pgvector · TimescaleDB │
└──────────────────────────────────────────────┘
```

## 🏗️ 项目结构

```
04-Large-model-aggregation/
├── go-gateway/              # Go 后端服务
│   ├── cmd/gateway/         # 入口
│   ├── internal/
│   │   ├── config/          # 配置加载 (Viper)
│   │   ├── handler/         # HTTP 处理器
│   │   ├── middleware/      # 中间件 (JWT, 限流, 日志)
│   │   ├── model/           # 数据模型
│   │   ├── provider/        # 供应商适配器
│   │   │   ├── openai/      # OpenAI (含兼容协议)
│   │   │   ├── anthropic/   # Anthropic Claude
│   │   │   ├── google/      # Google Gemini
│   │   │   ├── azure/       # Azure OpenAI
│   │   │   └── ollama/      # Ollama 本地模型
│   │   ├── repo/            # 数据访问层
│   │   ├── router/          # 智能路由引擎
│   │   ├── service/         # 业务逻辑层
│   │   └── stream/          # SSE 流式响应
│   ├── migrations/          # 数据库迁移脚本
│   ├── configs/             # 配置文件
│   ├── deploy/              # K8s & Helm 部署清单
│   ├── scripts/             # 运维脚本 (压测等)
│   ├── sdk/python/          # Python SDK
│   └── docs/                # OpenAPI 文档
├── admin-frontend/          # Vue 3 管理后台
│   └── src/
│       ├── pages/           # 12 个功能页面
│       ├── api/             # API 调用层
│       └── layouts/         # 布局组件
└── architecture/            # 架构设计文档
```

## 🚀 快速开始

### 前置条件

- Go 1.25+
- Node.js 18+
- PostgreSQL 17+ (含 pgvector 扩展)
- Redis 7+
- Docker (可选)

### 1. 启动数据库

```bash
# PostgreSQL (Docker)
docker run -d --name postgres17_container \
  -e POSTGRES_USER=gateway \
  -e POSTGRES_PASSWORD=gateway123 \
  -e POSTGRES_DB=llm_gateway \
  -p 5432:5432 postgres:17

# 安装 pgvector 扩展
docker exec postgres17_container apt-get update -qq && \
docker exec postgres17_container apt-get install -y -qq postgresql-17-pgvector
docker exec postgres17_container psql -U postgres -d llm_gateway \
  -c "CREATE EXTENSION IF NOT EXISTS vector;"

# Redis (Docker)
docker run -d --name redis -p 6379:6379 redis:7 --requirepass 123456
```

### 2. 初始化数据库

```bash
cd go-gateway
for f in migrations/*.up.sql; do
  docker exec -i postgres17_container psql -U gateway -d llm_gateway < "$f"
done
```

### 3. 启动后端

```bash
cd go-gateway
cp configs/config.dev.yaml configs/config.yaml
go run cmd/gateway/main.go
# 服务启动在 :8080
```

### 4. 启动前端

```bash
cd admin-frontend
npm install
npm run dev
# 管理后台启动在 :5173
```

### 5. 登录管理后台

- 访问 `http://localhost:5173`
- 默认账号：`admin` / `admin123`

## 📡 API 使用示例

### Chat Completion (OpenAI 兼容)

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "你好"}],
    "stream": false
  }'
```

### 流式响应

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-2.5-flash",
    "messages": [{"role": "user", "content": "讲个故事"}],
    "stream": true
  }'
```

### 使用本地 Ollama 模型

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen3.5:9b",
    "messages": [{"role": "user", "content": "解释量子计算"}]
  }'
```

### Python SDK

```python
from llm_gateway import Client

client = Client(base_url="http://localhost:8080", api_key="your-api-key")
resp = client.chat("gpt-4o", [{"role": "user", "content": "你好"}])
print(resp.choices[0].message.content)
```

## ⚙️ 支持的供应商

| 供应商 | 协议 | 支持模型 |
|--------|------|----------|
| OpenAI | OpenAI API | GPT-4o, GPT-4o-mini, o1 等 |
| Anthropic | Claude API | Claude Sonnet 4, Claude Haiku 等 |
| Google | Gemini API | Gemini 2.5 Pro/Flash 等 |
| Azure OpenAI | Azure API | GPT-4o (Azure 部署) |
| DeepSeek | OpenAI 兼容 | DeepSeek-Chat, DeepSeek-Coder |
| Ollama | OpenAI 兼容 | Qwen, LLaMA, Mistral 等本地模型 |

## 🛠️ 管理后台功能

| 页面 | 功能 |
|------|------|
| 仪表板 | 请求量、Token 用量、成本概览 |
| 租户管理 | 租户 CRUD、预算配置 |
| API Key | 密钥管理、权限分配 |
| 供应商 | 供应商配置、健康状态 |
| 模型管理 | 模型配置、定价、状态 |
| 账单 & 用量 | 月度计费、用量趋势 |
| 告警规则 | 阈值告警配置 |
| A/B 实验 | 模型对比实验 |
| 内容过滤 | 敏感信息过滤规则 |
| Webhook | 事件通知配置 |
| 用户管理 | 管理员用户 CRUD、角色分配 |
| 审计日志 | 操作审计记录 |

## 📖 相关文档

- [架构设计文档](./architecture/)
- [OpenAPI 文档](./go-gateway/docs/openapi.yaml)
- [Python SDK](./go-gateway/sdk/python/)
- [Helm Chart](./go-gateway/deploy/helm/llm-gateway/)
- [K8s 部署清单](./go-gateway/deploy/k8s/)

## 📄 许可证

MIT License
