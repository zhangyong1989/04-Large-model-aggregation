#!/usr/bin/env bash
# scripts/benchmark.sh — LLM Gateway 性能压测脚本
# 依赖: hey (go install github.com/rakyll/hey@latest)
#
# 用法:
#   ./scripts/benchmark.sh [target_url] [api_key]
#   GATEWAY_URL=http://localhost:8080 API_KEY=sk-test ./scripts/benchmark.sh

set -euo pipefail

GATEWAY_URL="${1:-${GATEWAY_URL:-http://localhost:8080}}"
API_KEY="${2:-${API_KEY:-sk-test-key-001}}"
CONCURRENCY="${CONCURRENCY:-10}"
REQUESTS="${REQUESTS:-200}"
DURATION="${DURATION:-30s}"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}╔══════════════════════════════════════════════╗${NC}"
echo -e "${CYAN}║   LLM Gateway 性能压测                       ║${NC}"
echo -e "${CYAN}╠══════════════════════════════════════════════╣${NC}"
echo -e "${CYAN}║ URL:         ${GATEWAY_URL}${NC}"
echo -e "${CYAN}║ API Key:     ${API_KEY:0:10}...${NC}"
echo -e "${CYAN}║ Concurrency: ${CONCURRENCY}${NC}"
echo -e "${CYAN}║ Requests:    ${REQUESTS}${NC}"
echo -e "${CYAN}╚══════════════════════════════════════════════╝${NC}"

# 检查 hey 是否安装
if ! command -v hey &> /dev/null; then
    echo -e "${YELLOW}Installing 'hey' load testing tool...${NC}"
    go install github.com/rakyll/hey@latest
fi

# ============================================================
# Test 1: Health Check (基准)
# ============================================================
echo -e "\n${GREEN}━━━ Test 1: Health Check Baseline ━━━${NC}"
hey -n "${REQUESTS}" -c "${CONCURRENCY}" \
    "${GATEWAY_URL}/healthz" 2>&1 | tail -20

# ============================================================
# Test 2: Non-Streaming Chat Completion
# ============================================================
CHAT_BODY='{
  "model": "gpt-4o-mini",
  "messages": [{"role": "user", "content": "Say hello in one word."}],
  "max_tokens": 10,
  "stream": false
}'

echo -e "\n${GREEN}━━━ Test 2: Non-Streaming Chat Completion ━━━${NC}"
echo -e "${YELLOW}(${CONCURRENCY} concurrent, ${REQUESTS} requests)${NC}"
hey -n "${REQUESTS}" -c "${CONCURRENCY}" \
    -m POST \
    -H "Authorization: Bearer ${API_KEY}" \
    -H "Content-Type: application/json" \
    -d "${CHAT_BODY}" \
    "${GATEWAY_URL}/v1/chat/completions" 2>&1 | tail -25

# ============================================================
# Test 3: Streaming Chat Completion
# ============================================================
STREAM_BODY='{
  "model": "gpt-4o-mini",
  "messages": [{"role": "user", "content": "Count from 1 to 5."}],
  "max_tokens": 50,
  "stream": true
}'

echo -e "\n${GREEN}━━━ Test 3: Streaming Chat Completion ━━━${NC}"
echo -e "${YELLOW}(${CONCURRENCY} concurrent, ${REQUESTS} requests)${NC}"
hey -n "${REQUESTS}" -c "${CONCURRENCY}" \
    -m POST \
    -H "Authorization: Bearer ${API_KEY}" \
    -H "Content-Type: application/json" \
    -d "${STREAM_BODY}" \
    "${GATEWAY_URL}/v1/chat/completions" 2>&1 | tail -25

# ============================================================
# Test 4: High Concurrency Burst
# ============================================================
BURST_CONCURRENCY=$((CONCURRENCY * 5))
BURST_REQUESTS=$((REQUESTS * 2))

echo -e "\n${GREEN}━━━ Test 4: High Concurrency Burst ━━━${NC}"
echo -e "${YELLOW}(${BURST_CONCURRENCY} concurrent, ${BURST_REQUESTS} requests)${NC}"
hey -n "${BURST_REQUESTS}" -c "${BURST_CONCURRENCY}" \
    -m POST \
    -H "Authorization: Bearer ${API_KEY}" \
    -H "Content-Type: application/json" \
    -d "${CHAT_BODY}" \
    "${GATEWAY_URL}/v1/chat/completions" 2>&1 | tail -25

# ============================================================
# Test 5: Models Endpoint (轻量级 API)
# ============================================================
echo -e "\n${GREEN}━━━ Test 5: Models List Endpoint ━━━${NC}"
hey -n "${REQUESTS}" -c "${CONCURRENCY}" \
    -H "Authorization: Bearer ${API_KEY}" \
    "${GATEWAY_URL}/v1/models" 2>&1 | tail -20

# ============================================================
# Test 6: Sustained Load (持续压力)
# ============================================================
echo -e "\n${GREEN}━━━ Test 6: Sustained Load (${DURATION}) ━━━${NC}"
echo -e "${YELLOW}(${CONCURRENCY} concurrent for ${DURATION})${NC}"
hey -z "${DURATION}" -c "${CONCURRENCY}" \
    -m POST \
    -H "Authorization: Bearer ${API_KEY}" \
    -H "Content-Type: application/json" \
    -d "${CHAT_BODY}" \
    "${GATEWAY_URL}/v1/chat/completions" 2>&1 | tail -25

echo -e "\n${CYAN}━━━ Benchmark Complete ━━━${NC}"
echo -e "${GREEN}Check Grafana dashboard for detailed metrics: http://localhost:3000${NC}"
