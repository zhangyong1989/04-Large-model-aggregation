.PHONY: build run dev test test-integration lint migrate-up docker-up docker-down bench

build:
	go build -o bin/gateway ./cmd/gateway

run:
	go run ./cmd/gateway --config configs/config.dev.yaml

dev:
	air -c .air.toml

test:
	go test ./... -v -race -cover

test-integration:
	go test ./test/integration/... -v -tags=integration

lint:
	golangci-lint run ./...

bench:
	chmod +x scripts/benchmark.sh && ./scripts/benchmark.sh

docker-up:
	cd deploy && docker compose up -d

docker-down:
	cd deploy && docker compose down

docker-build:
	docker build -f deploy/docker/Dockerfile -t llm-gateway:latest .
