# 🚀 LLM Gateway — 大規模言語モデル統合ゲートウェイ

[中文](./README.md) | [English](./README_EN.md) | [Deutsch](./README_DE.md)

> エンタープライズグレードの大規模言語モデル統合アクセス＆インテリジェントルーティングゲートウェイ。OpenAI、Anthropic、Google Gemini、Azure OpenAI、DeepSeek、Ollamaなど6以上のプロバイダーに対応し、スマートルーティング、コスト管理、課金、コンテンツモデレーション、セマンティックキャッシュなどのコア機能を提供します。

---

## ✨ 主な機能

- 🔀 **マルチプロバイダー統合アクセス** — 1つのOpenAI互換APIで、バックエンドが6以上のプロバイダーに透過的にルーティング
- 🧠 **スマートルーティングエンジン** — cost-first / quality-first / balanced / latency-first 複数戦略対応
- 💰 **コスト管理 & 課金** — リアルタイム予算管理、使用量追跡、月次課金レポート
- 🔄 **自動フェイルオーバー** — フォールバックチェーン + ヘルスチェック + 指数バックオフでSLA保証
- 🛡️ **コンテンツセキュリティフィルタリング** — キーワード + 正規表現ルールで機密情報漏洩をブロック
- 🗄️ **セマンティックキャッシュ** — pgvectorベースのベクトル類似度キャッシュで重複リクエストコストを削減
- 🔐 **RBACアクセス制御** — JWT認証 + 4段階ロール（super_admin / admin / operator / viewer）
- 📊 **Prometheusモニタリング** — リクエストレイテンシ、トークン使用量、プロバイダー成功率などのコア指標
- 🔔 **アラート & Webhook** — 閾値ベースアラート + Webhook通知（HMAC署名）
- 🧪 **A/Bテストフレームワーク** — モデル比較実験、加重ランダムトラフィック分割
- 📝 **監査ログ** — 完全な操作監査トレイル
- 🖥️ **管理ダッシュボード** — Vue 3 + Element Plus フル機能管理画面
- 🐳 **K8s対応** — Helm Chart + HPA + Prometheus ServiceMonitor

## 📐 アーキテクチャ概要

```
┌─────────────────────────────────────────────┐
│            クライアント / SDK                 │
└────────────────────┬────────────────────────┘
                     │ OpenAI互換API
┌────────────────────▼────────────────────────┐
│            APIゲートウェイ (Gin)              │
│  認証 · レート制限 · ログ · Prometheusメトリクス │
├──────────────────────────────────────────────┤
│         スマートルーティングエンジン             │
│  戦略選択 · ヘルスチェック · フォールバック · A/B │
├──────────────────────────────────────────────┤
│          プロバイダーアダプター層               │
│  OpenAI · Anthropic · Google · Azure ·       │
│  DeepSeek · Ollama (ローカル)                 │
├──────────────────────────────────────────────┤
│             インフラストラクチャ層              │
│  PostgreSQL · Redis · pgvector · TimescaleDB │
└──────────────────────────────────────────────┘
```

## 🏗️ プロジェクト構成

```
04-Large-model-aggregation/
├── go-gateway/              # Goバックエンドサービス
│   ├── cmd/gateway/         # エントリーポイント
│   ├── internal/
│   │   ├── config/          # 設定ロード (Viper)
│   │   ├── handler/         # HTTPハンドラー
│   │   ├── middleware/      # ミドルウェア (JWT, レート制限, ログ)
│   │   ├── model/           # データモデル
│   │   ├── provider/        # プロバイダーアダプター
│   │   │   ├── openai/      # OpenAI（互換プロトコル含む）
│   │   │   ├── anthropic/   # Anthropic Claude
│   │   │   ├── google/      # Google Gemini
│   │   │   ├── azure/       # Azure OpenAI
│   │   │   └── ollama/      # Ollamaローカルモデル
│   │   ├── repo/            # データアクセス層
│   │   ├── router/          # スマートルーティングエンジン
│   │   ├── service/         # ビジネスロジック層
│   │   └── stream/          # SSEストリーミング
│   ├── migrations/          # データベースマイグレーション
│   ├── configs/             # 設定ファイル
│   ├── deploy/              # K8s & Helmデプロイメント
│   ├── scripts/             # 運用スクリプト（ベンチマーク等）
│   ├── sdk/python/          # Python SDK
│   └── docs/                # OpenAPIドキュメント
├── admin-frontend/          # Vue 3管理ダッシュボード
│   └── src/
│       ├── pages/           # 12の機能ページ
│       ├── api/             # APIクライアント層
│       └── layouts/         # レイアウトコンポーネント
└── architecture/            # アーキテクチャ設計ドキュメント
```

## 🚀 クイックスタート

### 前提条件

- Go 1.25+
- Node.js 18+
- PostgreSQL 17+（pgvector拡張含む）
- Redis 7+
- Docker（オプション）

### 1. データベースの起動

```bash
# PostgreSQL (Docker)
docker run -d --name postgres17_container \
  -e POSTGRES_USER=gateway \
  -e POSTGRES_PASSWORD=gateway123 \
  -e POSTGRES_DB=llm_gateway \
  -p 5432:5432 postgres:17

# pgvector拡張のインストール
docker exec postgres17_container apt-get update -qq && \
docker exec postgres17_container apt-get install -y -qq postgresql-17-pgvector
docker exec postgres17_container psql -U postgres -d llm_gateway \
  -c "CREATE EXTENSION IF NOT EXISTS vector;"

# Redis (Docker)
docker run -d --name redis -p 6379:6379 redis:7 --requirepass 123456
```

### 2. データベースの初期化

```bash
cd go-gateway
for f in migrations/*.up.sql; do
  docker exec -i postgres17_container psql -U gateway -d llm_gateway < "$f"
done
```

### 3. バックエンドの起動

```bash
cd go-gateway
cp configs/config.dev.yaml configs/config.yaml
go run cmd/gateway/main.go
# サービスが :8080 で起動
```

### 4. フロントエンドの起動

```bash
cd admin-frontend
npm install
npm run dev
# 管理ダッシュボードが :5173 で起動
```

### 5. ログイン

- `http://localhost:5173` にアクセス
- デフォルト認証情報: `admin` / `admin123`

## 📡 API使用例

### Chat Completion（OpenAI互換）

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "こんにちは"}],
    "stream": false
  }'
```

### ストリーミングレスポンス

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-2.5-flash",
    "messages": [{"role": "user", "content": "物語を聞かせてください"}],
    "stream": true
  }'
```

### ローカルOllamaモデルの使用

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen3.5:9b",
    "messages": [{"role": "user", "content": "量子コンピューティングを説明してください"}]
  }'
```

### Python SDK

```python
from llm_gateway import Client

client = Client(base_url="http://localhost:8080", api_key="your-api-key")
resp = client.chat("gpt-4o", [{"role": "user", "content": "こんにちは"}])
print(resp.choices[0].message.content)
```

## ⚙️ 対応プロバイダー

| プロバイダー | プロトコル | 対応モデル |
|-------------|-----------|-----------|
| OpenAI | OpenAI API | GPT-4o, GPT-4o-mini, o1 など |
| Anthropic | Claude API | Claude Sonnet 4, Claude Haiku など |
| Google | Gemini API | Gemini 2.5 Pro/Flash など |
| Azure OpenAI | Azure API | GPT-4o (Azureデプロイ) |
| DeepSeek | OpenAI互換 | DeepSeek-Chat, DeepSeek-Coder |
| Ollama | OpenAI互換 | Qwen, LLaMA, Mistral などのローカルモデル |

## 🛠️ 管理ダッシュボード機能

| ページ | 機能 |
|--------|------|
| ダッシュボード | リクエスト量、トークン使用量、コスト概要 |
| テナント管理 | テナントCRUD、予算設定 |
| APIキー | キー管理、権限割り当て |
| プロバイダー | プロバイダー設定、ヘルスステータス |
| モデル管理 | モデル設定、価格設定、ステータス |
| 課金 & 使用量 | 月次課金、使用量トレンド |
| アラートルール | 閾値ベースのアラート設定 |
| A/Bテスト | モデル比較実験 |
| コンテンツフィルター | 機密情報フィルタリングルール |
| Webhook | イベント通知設定 |
| ユーザー管理 | 管理者ユーザーCRUD、ロール割り当て |
| 監査ログ | 操作監査記録 |

## 📖 ドキュメント

- [アーキテクチャ設計（中国語）](./architecture/)
- [OpenAPI仕様](./go-gateway/docs/openapi.yaml)
- [Python SDK](./go-gateway/sdk/python/)
- [Helm Chart](./go-gateway/deploy/helm/llm-gateway/)
- [K8sマニフェスト](./go-gateway/deploy/k8s/)

## 📄 ライセンス

MIT License
