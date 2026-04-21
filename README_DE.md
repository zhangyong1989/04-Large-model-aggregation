# 🚀 LLM Gateway — Unified Gateway für große Sprachmodelle

[中文](./README.md) | [English](./README_EN.md) | [日本語](./README_JA.md)

> Ein Enterprise-Grade-Gateway für den einheitlichen Zugang und das intelligente Routing großer Sprachmodelle. Unterstützt 6+ Anbieter, darunter OpenAI, Anthropic, Google Gemini, Azure OpenAI, DeepSeek und Ollama, mit intelligentem Routing, Kostenkontrolle, Abrechnung, Inhaltsmoderation, semantischem Caching und mehr.

---

## ✨ Hauptfunktionen

- 🔀 **Multi-Anbieter-Zugang** — Eine OpenAI-kompatible API, transparentes Routing zu 6+ Anbietern
- 🧠 **Intelligente Routing-Engine** — cost-first / quality-first / balanced / latency-first Strategien
- 💰 **Kostenkontrolle & Abrechnung** — Echtzeit-Budgetverwaltung, Nutzungsverfolgung, monatliche Abrechnungsberichte
- 🔄 **Automatisches Failover** — Fallback-Ketten + Health-Checks + exponentielles Backoff für SLA-Garantie
- 🛡️ **Inhaltsicherheitsfilter** — Keyword- + Regex-Regeln zum Blockieren sensibler Datenlecks
- 🗄️ **Semantischer Cache** — pgvector-basiertes Vektor-Ähnlichkeits-Caching zur Reduzierung doppelter Anfragen
- 🔐 **RBAC-Zugriffskontrolle** — JWT-Authentifizierung + vier Rollenebenen (super_admin / admin / operator / viewer)
- 📊 **Prometheus-Monitoring** — Anfragelatenz, Token-Nutzung, Anbieter-Erfolgsrate und weitere Metriken
- 🔔 **Alarme & Webhooks** — Schwellenwert-Alarme + Webhook-Benachrichtigungen (HMAC-signiert)
- 🧪 **A/B-Test-Framework** — Modellvergleichsexperimente mit gewichteter zufälliger Traffic-Aufteilung
- 📝 **Audit-Protokollierung** — Vollständige Audit-Trails für alle Operationen
- 🖥️ **Admin-Dashboard** — Voll ausgestattete Verwaltungsoberfläche mit Vue 3 + Element Plus
- 🐳 **K8s-bereit** — Helm Chart + HPA + Prometheus ServiceMonitor

## 📐 Architekturübersicht

```
┌─────────────────────────────────────────────┐
│              Client / SDK                    │
└────────────────────┬────────────────────────┘
                     │ OpenAI-kompatible API
┌────────────────────▼────────────────────────┐
│            API-Gateway (Gin)                 │
│  Auth · Rate Limit · Logging · Prometheus    │
├──────────────────────────────────────────────┤
│       Intelligente Routing-Engine            │
│  Strategie · Health-Check · Fallback · A/B   │
├──────────────────────────────────────────────┤
│         Anbieter-Adapter-Schicht             │
│  OpenAI · Anthropic · Google · Azure ·       │
│  DeepSeek · Ollama (Lokal)                   │
├──────────────────────────────────────────────┤
│           Infrastruktur-Schicht              │
│  PostgreSQL · Redis · pgvector · TimescaleDB │
└──────────────────────────────────────────────┘
```

## 🏗️ Projektstruktur

```
04-Large-model-aggregation/
├── go-gateway/              # Go-Backend-Service
│   ├── cmd/gateway/         # Einstiegspunkt
│   ├── internal/
│   │   ├── config/          # Konfiguration (Viper)
│   │   ├── handler/         # HTTP-Handler
│   │   ├── middleware/      # Middleware (JWT, Rate Limit, Logging)
│   │   ├── model/           # Datenmodelle
│   │   ├── provider/        # Anbieter-Adapter
│   │   │   ├── openai/      # OpenAI (+ kompatible Protokolle)
│   │   │   ├── anthropic/   # Anthropic Claude
│   │   │   ├── google/      # Google Gemini
│   │   │   ├── azure/       # Azure OpenAI
│   │   │   └── ollama/      # Ollama lokale Modelle
│   │   ├── repo/            # Datenzugriffsschicht
│   │   ├── router/          # Intelligente Routing-Engine
│   │   ├── service/         # Geschäftslogikschicht
│   │   └── stream/          # SSE-Streaming
│   ├── migrations/          # Datenbankmigrationen
│   ├── configs/             # Konfigurationsdateien
│   ├── deploy/              # K8s & Helm-Manifeste
│   ├── scripts/             # Betriebsskripte (Benchmark usw.)
│   ├── sdk/python/          # Python SDK
│   └── docs/                # OpenAPI-Dokumentation
├── admin-frontend/          # Vue 3 Admin-Dashboard
│   └── src/
│       ├── pages/           # 12 Funktionsseiten
│       ├── api/             # API-Client-Schicht
│       └── layouts/         # Layout-Komponenten
└── architecture/            # Architektur-Designdokumente
```

## 🚀 Schnellstart

### Voraussetzungen

- Go 1.25+
- Node.js 18+
- PostgreSQL 17+ (mit pgvector-Erweiterung)
- Redis 7+
- Docker (optional)

### 1. Datenbanken starten

```bash
# PostgreSQL (Docker)
docker run -d --name postgres17_container \
  -e POSTGRES_USER=gateway \
  -e POSTGRES_PASSWORD=gateway123 \
  -e POSTGRES_DB=llm_gateway \
  -p 5432:5432 postgres:17

# pgvector-Erweiterung installieren
docker exec postgres17_container apt-get update -qq && \
docker exec postgres17_container apt-get install -y -qq postgresql-17-pgvector
docker exec postgres17_container psql -U postgres -d llm_gateway \
  -c "CREATE EXTENSION IF NOT EXISTS vector;"

# Redis (Docker)
docker run -d --name redis -p 6379:6379 redis:7 --requirepass 123456
```

### 2. Datenbank initialisieren

```bash
cd go-gateway
for f in migrations/*.up.sql; do
  docker exec -i postgres17_container psql -U gateway -d llm_gateway < "$f"
done
```

### 3. Backend starten

```bash
cd go-gateway
cp configs/config.dev.yaml configs/config.yaml
go run cmd/gateway/main.go
# Service startet auf :8080
```

### 4. Frontend starten

```bash
cd admin-frontend
npm install
npm run dev
# Admin-Dashboard startet auf :5173
```

### 5. Anmelden

- Öffnen Sie `http://localhost:5173`
- Standard-Anmeldedaten: `admin` / `admin123`

## 📡 API-Nutzungsbeispiele

### Chat Completion (OpenAI-kompatibel)

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hallo"}],
    "stream": false
  }'
```

### Streaming-Antwort

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-2.5-flash",
    "messages": [{"role": "user", "content": "Erzähle mir eine Geschichte"}],
    "stream": true
  }'
```

### Lokale Ollama-Modelle verwenden

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen3.5:9b",
    "messages": [{"role": "user", "content": "Erkläre Quantencomputing"}]
  }'
```

### Python SDK

```python
from llm_gateway import Client

client = Client(base_url="http://localhost:8080", api_key="your-api-key")
resp = client.chat("gpt-4o", [{"role": "user", "content": "Hallo"}])
print(resp.choices[0].message.content)
```

## ⚙️ Unterstützte Anbieter

| Anbieter | Protokoll | Modelle |
|----------|-----------|---------|
| OpenAI | OpenAI API | GPT-4o, GPT-4o-mini, o1 usw. |
| Anthropic | Claude API | Claude Sonnet 4, Claude Haiku usw. |
| Google | Gemini API | Gemini 2.5 Pro/Flash usw. |
| Azure OpenAI | Azure API | GPT-4o (Azure-Bereitstellung) |
| DeepSeek | OpenAI-kompatibel | DeepSeek-Chat, DeepSeek-Coder |
| Ollama | OpenAI-kompatibel | Qwen, LLaMA, Mistral und andere lokale Modelle |

## 🛠️ Admin-Dashboard-Funktionen

| Seite | Beschreibung |
|-------|-------------|
| Dashboard | Anfragevolumen, Token-Nutzung, Kostenübersicht |
| Mandanten | Mandanten-CRUD, Budgetkonfiguration |
| API-Schlüssel | Schlüsselverwaltung, Berechtigungszuweisung |
| Anbieter | Anbieterkonfiguration, Gesundheitsstatus |
| Modelle | Modellkonfiguration, Preisgestaltung, Status |
| Abrechnung & Nutzung | Monatliche Abrechnung, Nutzungstrends |
| Alarmregeln | Schwellenwertbasierte Alarmkonfiguration |
| A/B-Tests | Modellvergleichsexperimente |
| Inhaltsfilter | Regeln zur Filterung sensibler Daten |
| Webhooks | Ereignisbenachrichtigungskonfiguration |
| Benutzerverwaltung | Admin-Benutzer-CRUD, Rollenzuweisung |
| Audit-Protokolle | Audit-Aufzeichnungen |

## 📖 Dokumentation

- [Architekturdesign (Chinesisch)](./architecture/)
- [OpenAPI-Spezifikation](./go-gateway/docs/openapi.yaml)
- [Python SDK](./go-gateway/sdk/python/)
- [Helm Chart](./go-gateway/deploy/helm/llm-gateway/)
- [K8s-Manifeste](./go-gateway/deploy/k8s/)

## 📄 Lizenz

MIT License
