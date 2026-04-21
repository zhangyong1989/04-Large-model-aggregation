# Copilot Instructions for `04-Large-model-aggregation`

This folder currently contains architecture and implementation design docs (under `architecture/`), not a runnable codebase yet. Treat command snippets below as the documented target workflow from the technical方案 docs.

## Build, test, and lint commands

### Go path (from `architecture/05-详细技术方案.md`, Makefile section)

- Build services: `make build`
- Run gateway locally: `make run`
- Full tests: `make test` (expands to `go test ./... -v -race -cover`)
- Integration tests: `make test-integration` (expands to `go test ./test/integration/... -v -tags=integration`)
- Lint: `make lint` (expands to `golangci-lint run ./...`)
- Docker local stack: `make docker-up` / `make docker-down`

Single-test pattern:

- `go test ./... -run TestName -v`
- `go test ./test/integration/... -run TestName -tags=integration -v`

### Java path (from `architecture/06-详细技术方案-Java版.md`)

- Build core service jar: `gradle :gateway-core:bootJar --no-daemon -x test`
- Full tests (module-level): `gradle test --no-daemon`

Single-test pattern:

- `gradle test --tests "*ClassName.testMethod" --no-daemon`

## High-level architecture

Use this as the cross-document mental model (mainly `01`, `02`, `03`, `04`, `05`, `06`):

1. **API Gateway layer**: OpenAI-compatible external API (`/v1/chat/completions` etc.), handling auth, rate limits, validation, protocol normalization, and tracing/logging.
2. **Router Engine**: multi-stage routing pipeline — model resolve/alias → capability filter → provider availability filter → policy scoring (cost/latency/quality/balanced) → weighted load balancing → final provider/model selection with fallback chain.
3. **Provider adapter layer**: each provider implements one unified interface (`LLMProvider` in both Go/Java方案), with request/response transformation and SSE stream adaptation.
4. **Cost and billing pipeline**: pre-request budget/quota guardrails, in-flight optimization (routing + cache + prompt/context control), post-request metering/reporting (Kafka + ClickHouse + PostgreSQL summaries).
5. **Dynamic config and operations**: route rules, model metadata, and tenant overrides are designed for hot-update and multi-region high availability.

Recommended read order for context building: `01-核心架构设计.md` → `02-接入流程设计.md` → `03-智能路由机制.md` → `04-成本管控方案.md` → (`05` Go or `06` Java).

## Key conventions in this repository

- **Protocol contract is OpenAI-compatible at the edge**, but internally all providers are normalized through a shared provider interface and unified DTOs/chunks.
- **Streaming is first-class**: prioritize SSE transparent forwarding and incremental token/accounting during stream handling.
- **Routing is policy-driven and tenant-aware**: aliases (`best`, `cheapest`, etc.), equivalence groups, fallback chains, and tenant overrides are core concepts, not optional extras.
- **Cost governance is a first-order concern**: model selection, budget checks, and billing accuracy are coupled design constraints across gateway/router/billing.
- **Error normalization is explicit**: provider-specific failures should be mapped to unified error semantics/codes.
- **Two implementation blueprints exist (Go and Java)** for the same architecture; keep terminology and boundaries consistent when drafting or generating code.

## Copilot cloud agent setup

`/.github/workflows/copilot-setup-steps.yml` provisions PostgreSQL 16 for Copilot cloud-agent sessions with:

- host `127.0.0.1`
- port `5432`
- database `llm_gateway`
- user `gateway`
- password `gateway123`

Use these connection values in session scripts/tests when you need a local PostgreSQL dependency during Copilot runs.
