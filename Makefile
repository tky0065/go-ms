.PHONY: up down build test lint proto gen-keys help

SERVICES := api-gateway user-service project-service task-service notification-service

## up: Start all services with Docker Compose
up:
	docker compose up --build -d

## down: Stop all services and remove volumes
down:
	docker compose down -v

## build: Build all services (from workspace root, supports local module imports)
build:
	@for svc in $(SERVICES); do \
		echo "→ Building $$svc..."; \
		go build -o /tmp/bin_$$svc ./$$svc/cmd/...; \
	done

## test: Run tests for all services (from workspace root)
test:
	go test -race -count=1 \
		./user-service/... \
		./project-service/... \
		./task-service/... \
		./notification-service/... \
		./api-gateway/...

## test-verbose: Run tests with verbose output
test-verbose:
	go test -v -race -count=1 \
		./user-service/... \
		./project-service/... \
		./task-service/... \
		./notification-service/... \
		./api-gateway/...

## lint: Run golangci-lint on all services
lint:
	@for svc in $(SERVICES) shared; do \
		echo "→ Linting $$svc..."; \
		(cd $$svc && golangci-lint run ./...); \
	done

## tidy: Run go mod tidy on all modules
tidy:
	@for svc in $(SERVICES) shared; do \
		echo "→ Tidying $$svc..."; \
		(cd $$svc && go mod tidy); \
	done
	go work sync

## proto: Generate Go code from .proto files
proto:
	@command -v protoc >/dev/null 2>&1 || { echo "protoc not found. Install: brew install protobuf"; exit 1; }
	@command -v protoc-gen-go >/dev/null 2>&1 || go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@command -v protoc-gen-go-grpc >/dev/null 2>&1 || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		shared/proto/user/user.proto \
		shared/proto/project/project.proto

## gen-keys: Generate RS256 key pair for JWT (saved to user-service/keys/)
gen-keys:
	mkdir -p user-service/keys
	openssl genrsa -out user-service/keys/private.pem 2048
	openssl rsa -in user-service/keys/private.pem -pubout -out user-service/keys/public.pem
	@echo "✅ Keys generated in user-service/keys/"
	@echo "   Copy user-service/keys/public.pem → api-gateway/keys/public.pem"

## copy-keys: Copy public key from user-service to api-gateway (needed for JWT validation)
copy-keys:
	mkdir -p api-gateway/keys
	cp user-service/keys/public.pem api-gateway/keys/public.pem
	@echo "✅ Public key copied to api-gateway/keys/"

## logs: Tail logs for all services
logs:
	docker compose logs -f user-service project-service task-service notification-service api-gateway

## ps: Show running containers
ps:
	docker compose ps

## help: Show this help
help:
	@grep -E '^## ' Makefile | sed 's/## //'

## release-shared: Publish shared module and update all services (usage: make release-shared VERSION=v0.2.0)
release-shared:
	@test -n "$(VERSION)" || { echo "Usage: make release-shared VERSION=vX.Y.Z"; exit 1; }
	./scripts/release-shared.sh $(VERSION)
