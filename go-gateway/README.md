# LLM Gateway — Go 版

大语言模型聚合网关服务，提供 OpenAI 兼容的统一 API 接口，支持多 Provider、多租户、流式响应。

## 前置条件

| 依赖 | 版本要求 | 说明 |
|------|---------|------|
| Go | ≥ 1.22 | 编译运行 |
| PostgreSQL | ≥ 14 | 主数据库 |
| Redis | ≥ 6 | 限流计数 |

---

## 快速启动

### 方式一：使用 Docker Compose（推荐初次体验）

自动启动 PostgreSQL + Redis + Gateway，并执行数据库初始化：

```bash
cd deploy
docker compose up -d
```

服务地址：`http://localhost:8080`

### 方式二：已有 PostgreSQL 和 Redis

如果你已经有运行中的 PostgreSQL 和 Redis，按以下步骤初始化。

#### 1. 创建数据库

```bash
# 连接到已有的 PostgreSQL（以默认超级用户为例）
psql -h <PG_HOST> -U postgres

# 在 psql 中执行：
CREATE USER gateway WITH PASSWORD 'gateway123';
CREATE DATABASE llm_gateway OWNER gateway;
\q
```

#### 2. 执行数据库迁移

```bash
psql -h <PG_HOST> -U gateway -d llm_gateway -f migrations/001_init.up.sql
```

这会创建 5 张表 (`tenant`, `api_key`, `provider`, `model`, `request_log`) 并写入初始数据：
- 默认租户：`default`
- 默认 API Key：`sk-test-key-for-development-only-do-not-use-in-prod`
- OpenAI Provider（需替换真实 API Key，见下方配置）

#### 3. 修改配置

编辑 `configs/config.dev.yaml`，替换为你的实际连接信息：

```yaml
database:
  dsn: "postgres://gateway:gateway123@<PG_HOST>:5432/llm_gateway?sslmode=disable"

redis:
  addr: "<REDIS_HOST>:6379"
  password: "<REDIS_PASSWORD>"  # 无密码留空
```

#### 4. 配置 OpenAI API Key

在数据库中更新 Provider 的 API Key：

```sql
UPDATE provider
SET auth_config = '{"api_key": "sk-你的真实OpenAI密钥"}'
WHERE id = 'openai';
```

#### 5. 启动网关

```bash
# 直接运行
make run

# 或手动指定配置文件
go run ./cmd/gateway -config configs/config.dev.yaml

# 或先编译再运行
make build
./bin/gateway -config configs/config.dev.yaml
```

---

## 验证服务

```bash
# 健康检查
curl http://localhost:8080/healthz

# 就绪检查（验证 DB + Redis 连通性）
curl http://localhost:8080/readyz

# 查看可用模型
curl http://localhost:8080/v1/models \
  -H "Authorization: Bearer sk-test-key-for-development-only-do-not-use-in-prod"

# 发送 Chat 请求（非流式）
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sk-test-key-for-development-only-do-not-use-in-prod" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o-mini",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'

# 发送 Chat 请求（流式）
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sk-test-key-for-development-only-do-not-use-in-prod" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o-mini",
    "messages": [{"role": "user", "content": "Hello!"}],
    "stream": true
  }'
```

---

## 数据库重置

如需完全重置数据库：

```bash
psql -h <PG_HOST> -U gateway -d llm_gateway -f migrations/001_init.down.sql
psql -h <PG_HOST> -U gateway -d llm_gateway -f migrations/001_init.up.sql
```

---

## 常用 Make 命令

| 命令 | 说明 |
|------|------|
| `make build` | 编译到 `bin/gateway` |
| `make run` | 开发模式运行 |
| `make test` | 运行单元测试 |
| `make lint` | 代码检查 (需安装 golangci-lint) |
| `make docker-up` | Docker Compose 启动全部服务 |
| `make docker-down` | Docker Compose 停止全部服务 |
| `make docker-build` | 构建 Docker 镜像 |

---

## 项目结构

```
go-gateway/
├── cmd/gateway/main.go       # 入口：配置加载 → DB/Redis → Provider注册 → 路由 → HTTP Server
├── configs/
│   ├── config.yaml            # 生产配置模板
│   ├── config.dev.yaml        # 开发环境配置
│   └── providers.yaml         # Provider 配置（未启用，数据库优先）
├── deploy/
│   ├── docker-compose.yml     # PostgreSQL + Redis + Gateway
│   └── docker/
│       ├── Dockerfile         # 多阶段构建，生产镜像 ~20MB
│       └── Dockerfile.dev     # 开发镜像（含 air 热重载）
├── internal/
│   ├── config/                # 配置结构 + Viper 加载
│   ├── handler/               # HTTP Handler (chat, models, health)
│   ├── middleware/            # auth, ratelimit, logger, recovery, cors
│   ├── model/                 # GORM 数据模型
│   ├── pkg/                   # 内部工具包 (crypto, errors, resp)
│   ├── provider/              # LLM Provider 抽象 + OpenAI 实现
│   ├── repo/                  # 数据访问层
│   ├── router/                # 模型路由引擎
│   ├── service/               # 业务逻辑层
│   └── stream/                # SSE 流式写入
├── migrations/                # SQL 迁移文件
└── Makefile
```

---

## 环境变量覆盖

配置文件中的所有字段都支持环境变量覆盖，规则为字段路径用 `_` 拼接并大写：

```bash
export DATABASE_DSN="postgres://user:pass@host:5432/dbname?sslmode=disable"
export REDIS_ADDR="redis-host:6379"
export SERVER_ADDR=":9090"
export LOGGING_LEVEL="info"
```
