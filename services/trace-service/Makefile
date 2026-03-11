# Trace Service Makefile

.PHONY: help build run test clean deps migrate

# 变量定义
BINARY_NAME=trace-service
BINARY_UNIX=$(BINARY_NAME)_unix
MAIN_FILE=cmd/http/main.go
CONFIG_FILE=configs/config.yaml

# 默认目标
help: ## 显示帮助信息
	@echo "Trace Service 构建工具"
	@echo ""
	@echo "可用命令:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# 构建目标
build: ## 构建服务
	@echo "🔨 构建 Trace Service..."
	@go build -o bin/$(BINARY_NAME) $(MAIN_FILE)
	@echo "✅ 构建完成: bin/$(BINARY_NAME)"

build-linux: ## 构建 Linux 版本
	@echo "🔨 构建 Linux 版本..."
	@GOOS=linux GOARCH=amd64 go build -o bin/$(BINARY_UNIX) $(MAIN_FILE)
	@echo "✅ 构建完成: bin/$(BINARY_UNIX)"

# 运行目标
run: build ## 构建并运行服务
	@echo "🚀 启动 Trace Service..."
	@./bin/$(BINARY_NAME)

dev: ## 开发模式运行（自动重新加载）
	@echo "🔄 开发模式运行..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "⚠️  Air 未安装，使用 go run 运行"; \
		go run $(MAIN_FILE); \
	fi

# 测试目标
test: ## 运行测试
	@echo "🧪 运行测试..."
	@go test -v ./...

test-coverage: ## 运行测试并生成覆盖率报告
	@echo "🧪 运行测试并生成覆盖率报告..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ 覆盖率报告已生成: coverage.html"

# 依赖管理
deps: ## 下载依赖
	@echo "📦 下载依赖..."
	@go mod download
	@go mod tidy
	@echo "✅ 依赖管理完成"

deps-vendor: ## 创建 vendor 目录
	@echo "📦 创建 vendor 目录..."
	@go mod vendor
	@echo "✅ vendor 目录创建完成"

# 数据库迁移
migrate: ## 运行数据库迁移
	@echo "🗄️ 运行数据库迁移..."
	@go run cmd/migrate/main.go

# 清理目标
clean: ## 清理构建文件
	@echo "🧹 清理构建文件..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "✅ 清理完成"

# 安装工具
install-tools: ## 安装开发工具
	@echo "🛠️ 安装开发工具..."
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "✅ 工具安装完成"

# 代码质量检查
lint: ## 运行代码质量检查
	@echo "🔍 运行代码质量检查..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "⚠️  golangci-lint 未安装，跳过检查"; \
	fi

# 格式化代码
fmt: ## 格式化代码
	@echo "✨ 格式化代码..."
	@go fmt ./...
	@echo "✅ 代码格式化完成"

# 生成文档
docs: ## 生成 API 文档
	@echo "📚 生成 API 文档..."
	@if command -v swag > /dev/null; then \
		swag init -g $(MAIN_FILE); \
		echo "✅ API 文档生成完成"; \
	else \
		echo "⚠️  swag 未安装，跳过文档生成"; \
	fi

# 性能分析
bench: ## 运行性能基准测试
	@echo "⚡ 运行性能基准测试..."
	@go test -bench=. -benchmem ./...

# 显示服务状态
status: ## 显示服务状态
	@echo "📊 服务状态检查..."
	@if pgrep -f $(BINARY_NAME) > /dev/null; then \
		echo "✅ 服务正在运行"; \
		echo "进程ID: $$(pgrep -f $(BINARY_NAME))"; \
	else \
		echo "❌ 服务未运行"; \
	fi

# 停止服务
stop: ## 停止服务
	@echo "🛑 停止服务..."
	@pkill -f $(BINARY_NAME) || echo "服务未运行"
	@echo "✅ 服务已停止"

# 重启服务
restart: stop run ## 重启服务

# 显示帮助
.DEFAULT_GOAL := help
