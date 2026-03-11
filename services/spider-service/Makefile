.PHONY: build run test clean deps

# 构建参数
BINARY_NAME=spider-service
BUILD_DIR=bin

# 默认目标
all: deps build

# 安装依赖
deps:
	go mod tidy
	go mod download

# 构建
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# 运行
run: build
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# 开发模式运行
dev:
	@echo "Running in development mode..."
	go run main.go

# 测试
test:
	@echo "Running tests..."
	go test -v ./...

# 测试覆盖率
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# 清理
clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	go clean

# 安装
install: build
	@echo "Installing $(BINARY_NAME)..."
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "Installation complete"

# 数据库初始化
db-init:
	@echo "Initializing database..."
	mysql -h localhost -u root -p12345678 -e "CREATE DATABASE IF NOT EXISTS spider_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 检查环境
check-env:
	@echo "Checking environment..."
	@command -v go >/dev/null 2>&1 || { echo "Go is not installed"; exit 1; }
	@command -v mysql >/dev/null 2>&1 || { echo "MySQL client is not installed"; exit 1; }
	@echo "Environment check passed"

# 帮助
help:
	@echo "Available targets:"
	@echo "  all          - Install dependencies and build"
	@echo "  deps         - Install Go dependencies"
	@echo "  build        - Build the binary"
	@echo "  run          - Build and run"
	@echo "  dev          - Run in development mode"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage report"
	@echo "  clean        - Clean build artifacts"
	@echo "  install      - Install to system"
	@echo "  db-init      - Initialize database"
	@echo "  check-env    - Check environment requirements"
	@echo "  help         - Show this help message"
