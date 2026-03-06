.PHONY: help test test-race test-coverage test-quick lint fmt build clean \
	validate examples run-example dev setup install-tools coverage-report \
	bench profile docker-build docker-clean docs api integration-test

# Color codes for output
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[0;33m
RED := \033[0;31m
NC := \033[0m # No Color

# Default target
help:
	@echo "$(BLUE)╔════════════════════════════════════════════════════════════════╗$(NC)"
	@echo "$(BLUE)║          Morpheus Library - Developer Makefile               ║$(NC)"
	@echo "$(BLUE)╚════════════════════════════════════════════════════════════════╝$(NC)"
	@echo ""
	@echo "$(GREEN)🏗️  BUILD & COMPILE$(NC)"
	@echo "  $(YELLOW)make build$(NC)              Build binary"
	@echo "  $(YELLOW)make clean$(NC)              Clean build artifacts"
	@echo ""
	@echo "$(GREEN)🧪 TESTING$(NC)"
	@echo "  $(YELLOW)make test$(NC)               Run all tests"
	@echo "  $(YELLOW)make test-quick$(NC)         Run tests (no cache)"
	@echo "  $(YELLOW)make test-race$(NC)          Run tests with race detector"
	@echo "  $(YELLOW)make test-coverage$(NC)      Run tests with coverage report"
	@echo "  $(YELLOW)make coverage-report$(NC)    Open coverage report in browser"
	@echo "  $(YELLOW)make integration-test$(NC)   Run integration tests only"
	@echo "  $(YELLOW)make bench$(NC)              Run benchmarks"
	@echo ""
	@echo "$(GREEN)📝 CODE QUALITY$(NC)"
	@echo "  $(YELLOW)make lint$(NC)               Run linters"
	@echo "  $(YELLOW)make fmt$(NC)                Format code"
	@echo "  $(YELLOW)make validate$(NC)           Full validation (tests + race + lint)"
	@echo ""
	@echo "$(GREEN)📚 DOCUMENTATION & API$(NC)"
	@echo "  $(YELLOW)make docs$(NC)               Generate API documentation"
	@echo "  $(YELLOW)make api$(NC)                Serve documentation locally (port 6060)"
	@echo ""
	@echo "$(GREEN)🚀 EXAMPLES$(NC)"
	@echo "  $(YELLOW)make examples$(NC)           List all available examples"
	@echo "  $(YELLOW)make run-example E=01$(NC)   Run example (01-07)"
	@echo "  $(YELLOW)make dev$(NC)                Development setup with auto-reload"
	@echo ""
	@echo "$(GREEN)🐳 DOCKER$(NC)"
	@echo "  $(YELLOW)make docker-build$(NC)       Build Docker image"
	@echo "  $(YELLOW)make docker-clean$(NC)       Clean Docker artifacts"
	@echo ""
	@echo "$(GREEN)⚙️  SETUP$(NC)"
	@echo "  $(YELLOW)make setup$(NC)              Initial project setup"
	@echo "  $(YELLOW)make install-tools$(NC)      Install required development tools"
	@echo ""

# ╔════════════════════════════════════════════════════════════════╗
# ║                     BUILD & COMPILE                            ║
# ╚════════════════════════════════════════════════════════════════╝

build:
	@echo "$(BLUE)🔨 Verifying library compiles...$(NC)"
	@go build ./...
	@echo "$(GREEN)✅ Build successful$(NC)"

clean:
	@echo "$(BLUE)🧹 Cleaning artifacts...$(NC)"
	@rm -rf bin/ dist/ coverage.out coverage.html *.prof *.test
	@rm -rf examples/*/*.prof examples/*/*.test
	@echo "$(GREEN)✅ Clean complete$(NC)"

# ╔════════════════════════════════════════════════════════════════╗
# ║                        TESTING                                 ║
# ╚════════════════════════════════════════════════════════════════╝

test:
	@echo "$(BLUE)🧪 Running all tests...$(NC)"
	@go test -v -timeout=10m ./...
	@echo "$(GREEN)✅ All tests passed$(NC)"

test-quick:
	@echo "$(BLUE)⚡ Running tests (no cache)...$(NC)"
	@go test -v -count=1 ./...

test-race:
	@echo "$(BLUE)🔍 Running tests with race detector...$(NC)"
	@go test -v -race -timeout=10m ./...
	@echo "$(GREEN)✅ No race conditions detected$(NC)"

test-coverage:
	@echo "$(BLUE)📊 Running tests with coverage...$(NC)"
	@go test -v -timeout=10m -coverprofile=coverage.out -covermode=atomic ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✅ Coverage report generated: coverage.html$(NC)"

coverage-report: test-coverage
	@echo "$(BLUE)📖 Opening coverage report...$(NC)"
	@open coverage.html || xdg-open coverage.html || echo "Open coverage.html manually"

integration-test:
	@echo "$(BLUE)🔗 Running integration tests...$(NC)"
	@go test -v -tags=integration -timeout=10m ./...
	@echo "$(GREEN)✅ Integration tests passed$(NC)"

bench:
	@echo "$(BLUE)⏱️  Running benchmarks...$(NC)"
	@go test -bench=. -benchmem -benchtime=5s ./...

profile:
	@echo "$(BLUE)📈 Creating CPU profile...$(NC)"
	@go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. -benchtime=10s ./...
	@echo "$(GREEN)✅ Profiles created: cpu.prof, mem.prof$(NC)"
	@echo "   Analyze: go tool pprof cpu.prof"

# ╔════════════════════════════════════════════════════════════════╗
# ║                     CODE QUALITY                               ║
# ╚════════════════════════════════════════════════════════════════╝

lint:
	@echo "$(BLUE)🔍 Running linters...$(NC)"
	@command -v golangci-lint >/dev/null 2>&1 || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@golangci-lint run ./... --timeout=5m
	@echo "$(GREEN)✅ No linting issues found$(NC)"

fmt:
	@echo "$(BLUE)🎨 Formatting code...$(NC)"
	@go fmt ./...
	@goimports -w .
	@echo "$(GREEN)✅ Code formatted$(NC)"

validate: test-race lint
	@echo "$(GREEN)✅ All validations passed!$(NC)"

# ╔════════════════════════════════════════════════════════════════╗
# ║                   DOCUMENTATION & API                          ║
# ╚════════════════════════════════════════════════════════════════╝

docs:
	@echo "$(BLUE)📚 Generating documentation...$(NC)"
	@go doc -all > docs/API.md
	@echo "$(GREEN)✅ Documentation generated: docs/API.md$(NC)"

api:
	@echo "$(BLUE)🌐 Starting godoc server (http://localhost:6060)...$(NC)"
	@godoc -http=:6060 -play &
	@echo "$(GREEN)✅ Open http://localhost:6060$(NC)"

# ╔════════════════════════════════════════════════════════════════╗
# ║                      EXAMPLES                                  ║
# ╚════════════════════════════════════════════════════════════════╝

examples:
	@echo "$(BLUE)📚 Available Examples:$(NC)"
	@echo ""
	@echo "  $(YELLOW)Example 01:$(NC) Config-Driven Cache"
	@echo "    cd examples/01_config_driven_cache && go run . -config config.memory.yaml"
	@echo ""
	@echo "  $(YELLOW)Example 02:$(NC) Config-Driven Queue"
	@echo "    cd examples/02_config_driven_queue && go run . -config config.inmemory.yaml"
	@echo ""
	@echo "  $(YELLOW)Example 03:$(NC) Transformer Factory"
	@echo "    cd examples/03_transformer_factory && go run . -config config.simple.yaml"
	@echo ""
	@echo "  $(YELLOW)Example 04:$(NC) Rule Engine YAML"
	@echo "    cd examples/04_rule_engine_yaml && go run . -config rules.customers.yaml"
	@echo ""
	@echo "  $(YELLOW)Example 05:$(NC) DAG Pipeline"
	@echo "    cd examples/05_dag_pipeline && go run . -config pipeline.simple.yaml"
	@echo ""
	@echo "  $(YELLOW)Example 06:$(NC) PII Workflow"
	@echo "    cd examples/06_pii_workflow && go run . -config workflow.gdpr.yaml"
	@echo ""
	@echo "  $(YELLOW)Example 07:$(NC) Production E-Commerce"
	@echo "    cd examples/07_production_ecommerce && go run . -config config.production.yaml"
	@echo ""

run-example:
	@if [ -z "$(E)" ]; then \
		echo "$(RED)❌ Error: Example number required$(NC)"; \
		echo "Usage: make run-example E=01"; \
		echo "Valid examples: 01, 02, 03, 04, 05, 06, 07"; \
		exit 1; \
	fi
	@EXAMPLE_DIR=$$(printf '%02d' $(E)); \
	EXAMPLE_PATH=$$(ls -d examples/$${EXAMPLE_DIR}_* 2>/dev/null | head -1); \
	if [ -z "$$EXAMPLE_PATH" ]; then \
		echo "$(RED)❌ Error: Example $${EXAMPLE_DIR} not found$(NC)"; \
		exit 1; \
	fi; \
	CONFIG_FILE=$$(ls $$EXAMPLE_PATH/*.yaml 2>/dev/null | head -1); \
	if [ -z "$$CONFIG_FILE" ]; then \
		echo "$(RED)❌ Error: No config file found in $$EXAMPLE_PATH$(NC)"; \
		exit 1; \
	fi; \
	echo "$(BLUE)🚀 Running example $${EXAMPLE_DIR}: $$EXAMPLE_PATH$(NC)"; \
	echo "$(BLUE)   Config: $$CONFIG_FILE$(NC)"; \
	cd $$EXAMPLE_PATH && go run . -config $$(basename $$CONFIG_FILE)

dev:
	@echo "$(BLUE)🔄 Starting development mode with auto-reload...$(NC)"
	@command -v air >/dev/null 2>&1 || (echo "$(YELLOW)Installing air...$(NC)" && go install github.com/cosmtrek/air@latest)
	@echo "$(YELLOW)Watching for changes (press Ctrl+C to stop)...$(NC)"
	@cd examples/01_config_driven_cache && air

# ╔════════════════════════════════════════════════════════════════╗
# ║                       DOCKER                                   ║
# ╚════════════════════════════════════════════════════════════════╝

docker-build:
	@echo "$(BLUE)🐳 Building Docker image...$(NC)"
	@docker build -t morpheus:latest .
	@echo "$(GREEN)✅ Docker image built: morpheus:latest$(NC)"

docker-clean:
	@echo "$(BLUE)🧹 Cleaning Docker artifacts...$(NC)"
	@docker rmi morpheus:latest 2>/dev/null || true
	@echo "$(GREEN)✅ Docker cleanup complete$(NC)"

# ╔════════════════════════════════════════════════════════════════╗
# ║                       SETUP                                    ║
# ╚════════════════════════════════════════════════════════════════╝

setup: install-tools
	@echo "$(BLUE)⚙️  Setting up project...$(NC)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)✅ Project setup complete$(NC)"

install-tools:
	@echo "$(BLUE)📦 Installing development tools...$(NC)"
	@echo "   Installing golangci-lint..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "   Installing goimports..."
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "   Installing air (live reload)..."
	@go install github.com/cosmtrek/air@latest
	@echo "   Installing govulncheck..."
	@go install golang.org/x/vuln/cmd/govulncheck@latest
	@echo "$(GREEN)✅ All tools installed$(NC)"