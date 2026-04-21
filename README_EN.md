# 🚀 LLM Gateway — Unified LLM Aggregation Gateway

[中文](./README.md) | [日本語](./README_JA.md) | [Deutsch](./README_DE.md)

> An enterprise-grade unified access and intelligent routing gateway for large language models. Supports 6+ providers including OpenAI, Anthropic, Google Gemini, Azure OpenAI, DeepSeek, and Ollama, with smart routing, cost control, billing, content moderation, semantic caching and more.

---

## ✨ Key Features

- 🔀 **Multi-Provider Unified Access** — One OpenAI-compatible API, transparent routing to 6+ providers
- 🧠 **Smart Routing Engine** — cost-first / quality-first / balanced / latency-first strategies
- 💰 **Cost Control & Billing** — Real-time budget enforcement, usage tracking, monthly billing reports
- 🔄 **Auto Failover** — Fallback chains + health checks + exponential backoff for SLA assurance
- 🛡️ **Content Safety Filtering** — Keyword + regex rules to block sensitive data leakage
- 🗄️ **Semantic Cache** — pgvector-based vector similarity caching to reduce duplicate request costs
- 🔐 **RBAC Access Control** — JWT auth + four-tier roles (super_admin / admin / operator / viewer)
- 📊 **Prometheus Monitoring** — Request latency, token usage, provider success rate and more
- 🔔 **Alerts & Webhooks** — Threshold-based alerts + webhook notifications (HMAC signed)
- 🧪 **A/B Experiment Framework** — Model comparison experiments with weighted random traffic splitting
- 📝 **Audit Logging** — Complete operation audit trail
- 🖥️ **Admin Dashboard** — Full-featured Vue 3 + Element Plus management interface
- 🐳 **K8s Ready** — Helm Chart + HPA + Prometheus ServiceMonitor

## 📐 Architecture Overview

```
┌─────────────────────────────────────────────┐
│              Client / SDK                    │
└────────────────────┬────────────────────────┘
                     │ OpenAI-compatible API
┌────────────────────▼────────────────────────┐
│             API Gateway (Gin)                │
│  Auth · Rate Limit · Logging · Prometheus    │
├──────────────────────────────────────────────┤
│          Smart Routing Engine                │
│  Strategy · Health Check · Fallback · A/B    │
├──────────────────────────────────────────────┤
│           Provider Adapter Layer             │
│  OpenAI · Anthropic · Google · Azure ·       │
│  DeepSeek · Ollama (Local)                   │
├──────────────────────────────────────────────┤
│            Infrastructure Layer              │
│  PostgreSQL · Redis · pgvector · TimescaleDB │
└──────────────────────────────────────────────┘
```

## 🏗️ Project Structure

```
04-Large-model-aggregation/
├── go-gateway/              # Go backend service
│   ├── cmd/gateway/         # Entry point
│   ├── internal/
│   │   ├── config/          # Configuration (Viper)
│   │   ├── handler/         # HTTP handlers
│   │   ├── middleware/      # Middleware (JWT, rate limit, logging)
│   │   ├── model/           # Data models
│   │   ├── provider/        # Provider adapters
│   │   │   ├── openai/      # OpenAI (+ compatible protocols)
│   │   │   ├── anthropic/   # Anthropic Claude
│   │   │   ├── google/      # Google Gemini
│   │   │   ├── azure/       # Azure OpenAI
│   │   │   └── ollama/      # Ollama local models
│   │   ├── repo/            # Data access layer
│   │   ├── router/          # Smart routing engine
│   │   ├── service/         # Business logic layer
│   │   └── stream/          # SSE streaming
│   ├── migrations/          # Database migrations
│   ├── configs/             # Config files
│   ├── deploy/              # K8s & Helm manifests
│   ├── scripts/             # Ops scripts (benchmark, etc.)
│   ├── sdk/python/          # Python SDK
│   └── docs/                # OpenAPI docs
├── admin-frontend/          # Vue 3 admin dashboard
│   └── src/
│       ├── pages/           # 12 feature pages
│       ├── api/             # API client layer
│       └── layouts/         # Layout components
└── architecture/            # Architecture design docs
```

## 🚀 Quick Start

### Prerequisites

- Go 1.25+
- Node.js 18+
- PostgreSQL 17+ (with pgvector extension)
- Redis 7+
- Docker (optional)

### 1. Start Databases

```bash
# PostgreSQL (Docker)
docker run -d --name postgres17_container \
  -e POSTGRES_USER=gateway \
  -e POSTGRES_PASSWORD=gateway123 \
  -e POSTGRES_DB=llm_gateway \
  -p 5432:5432 postgres:17

# Install pgvector extension
docker exec postgres17_container apt-get update -qq && \
docker exec postgres17_container apt-get install -y -qq postgresql-17-pgvector
docker exec postgres17_container psql -U postgres -d llm_gateway \
  -c "CREATE EXTENSION IF NOT EXISTS vector;"

# Redis (Docker)
docker run -d --name redis -p 6379:6379 redis:7 --requirepass 123456
```

### 2. Initialize Database

```bash
cd go-gateway
for f in migrations/*.up.sql; do
  docker exec -i postgres17_container psql -U gateway -d llm_gateway < "$f"
done
```

### 3. Start Backend

```bash
cd go-gateway
cp configs/config.dev.yaml configs/config.yaml
go run cmd/gateway/main.go
# Service starts on :8080
```

### 4. Start Frontend

```bash
cd admin-frontend
npm install
npm run dev
# Admin dashboard starts on :5173
```

### 5. Login

- Visit `http://localhost:5173`
- Default credentials: `admin` / `admin123`

## 📡 API Usage Examples

### Chat Completion (OpenAI Compatible)

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hello"}],
    "stream": false
  }'
```

### Streaming Response

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-2.5-flash",
    "messages": [{"role": "user", "content": "Tell me a story"}],
    "stream": true
  }'
```

### Using Local Ollama Models

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen3.5:9b",
    "messages": [{"role": "user", "content": "Explain quantum computing"}]
  }'
```

### Python SDK

```python
from llm_gateway import Client

client = Client(base_url="http://localhost:8080", api_key="your-api-key")
resp = client.chat("gpt-4o", [{"role": "user", "content": "Hello"}])
print(resp.choices[0].message.content)
```

## ⚙️ Supported Providers

| Provider | Protocol | Models |
|----------|----------|--------|
| OpenAI | OpenAI API | GPT-4o, GPT-4o-mini, o1, etc. |
| Anthropic | Claude API | Claude Sonnet 4, Claude Haiku, etc. |
| Google | Gemini API | Gemini 2.5 Pro/Flash, etc. |
| Azure OpenAI | Azure API | GPT-4o (Azure deployment) |
| DeepSeek | OpenAI-compatible | DeepSeek-Chat, DeepSeek-Coder |
| Ollama | OpenAI-compatible | Qwen, LLaMA, Mistral and other local models |

## 🛠️ Admin Dashboard Features

| Page | Description |
|------|-------------|
| Dashboard | Request volume, token usage, cost overview |
| Tenants | Tenant CRUD, budget configuration |
| API Keys | Key management, permission assignment |
| Providers | Provider configuration, health status |
| Models | Model configuration, pricing, status |
| Billing & Usage | Monthly billing, usage trends |
| Alert Rules | Threshold-based alert configuration |
| A/B Experiments | Model comparison experiments |
| Content Filters | Sensitive data filtering rules |
| Webhooks | Event notification configuration |
| User Management | Admin user CRUD, role assignment |
| Audit Logs | Operation audit records |

## 📖 Documentation

- [Architecture Design (Chinese)](./architecture/)
- [OpenAPI Spec](./go-gateway/docs/openapi.yaml)
- [Python SDK](./go-gateway/sdk/python/)
- [Helm Chart](./go-gateway/deploy/helm/llm-gateway/)
- [K8s Manifests](./go-gateway/deploy/k8s/)

## 📄 License

MIT License
