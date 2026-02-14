# A2A + MCP MVP - Build and Deployment
# One-command deployment: make deploy

.PHONY: build run test clean docker-build docker-up docker-down docker-logs deploy setup-env health-check help

# Default target
help:
	@echo "MVP Makefile targets:"
	@echo "  make build         - Build server binary"
	@echo "  make run           - Run server locally"
	@echo "  make test          - Run tests"
	@echo "  make setup-env     - Create .env from env.docker.example if missing"
	@echo "  make docker-build  - Build Docker image"
	@echo "  make docker-up     - Start containers (docker compose up -d)"
	@echo "  make docker-down   - Stop containers"
	@echo "  make docker-logs   - Tail container logs"
	@echo "  make health-check  - Run health check against running service"
	@echo "  make deploy        - Full deploy: setup-env, docker-build, docker-up, health-check"
	@echo "  make clean         - Remove build artifacts"

# Build the server binary
build:
	go build -o bin/server ./cmd/server

# Run server locally (uses config.yaml and .env)
run: build
	./bin/server --config config.yaml

# Run tests
test:
	go test ./...

# Create .env for Docker if it does not exist
setup-env:
	@if [ ! -f .env ]; then \
		cp env.docker.example .env; \
		echo "Created .env from env.docker.example"; \
	else \
		echo ".env already exists"; \
	fi

# Docker: build image
docker-build:
	docker compose build

# Docker: start services in background
docker-up: setup-env
	docker compose up -d

# Docker: stop services
docker-down:
	docker compose down

# Docker: view logs
docker-logs:
	docker compose logs -f

# Health check: requires service running (local or container)
# Usage: make health-check [URL=http://localhost:8080]
health-check:
	@URL="$${URL:-http://localhost:8080}"; \
	echo "Checking $$URL/health ..."; \
	curl -sf "$$URL/health" && echo " OK" || (echo "FAIL"; exit 1); \
	echo "Checking $$URL/ready ..."; \
	curl -sf "$$URL/ready" && echo " OK" || (echo "FAIL"; exit 1)

# One-command deployment: setup env, build image, start, then health check
deploy: setup-env docker-build docker-up
	@echo "Waiting for service to be ready..."
	@sleep 5
	@$(MAKE) health-check

# Remove build artifacts
clean:
	rm -rf bin/
	go clean -cache -testcache
