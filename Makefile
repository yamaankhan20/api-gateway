BINARY_NAME := gateway
MAIN_PATH   := ./cmd/gateway
IMAGE_NAME  := api-gateway
BIN_DIR     := bin

.PHONY: help build run test tidy fmt vet clean docker-build docker-up docker-down docker-logs docker-obs

help: ## Show targets
	@echo Usage: make [target]
	@echo   build        Compile gateway into bin/$(BINARY_NAME)
	@echo   run          Run gateway with go run
	@echo   test         Run all tests
	@echo   tidy fmt vet Go module / style checks
	@echo   clean        Remove bin/
	@echo   docker-build / docker-up / docker-down / docker-logs
	@echo   docker-obs   Stack + Prometheus + Jaeger (observability profile)

build: ## Compile gateway into $(BIN_DIR)/$(BINARY_NAME)
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY_NAME) $(MAIN_PATH)

run: ## Run gateway with go run
	go run $(MAIN_PATH)

test: ## Run all tests
	go test ./... -count=1 -race

tidy: ## go mod tidy
	go mod tidy

fmt: ## go fmt ./...
	go fmt ./...

vet: ## go vet ./...
	go vet ./...

clean: ## Remove build output
	rm -rf $(BIN_DIR)

docker-build: ## Build gateway image (docker compose)
	docker compose build gateway

docker-up: ## Start redis, consul, gateway
	docker compose up -d

docker-down: ## Stop compose stack
	docker compose down

docker-logs: ## Follow gateway logs
	docker compose logs -f gateway

docker-obs: ## Start stack + Prometheus + Jaeger (profile observability)
	docker compose --profile observability up -d
