# 用户服务 Makefile

# 定义变量
APP_NAME := user-service
HTTP_BIN := bin/http
GRPC_BIN := bin/grpc
PROTO_FILE := internal/grpc/user_service.proto
SCRIPT_DIR := scripts
CONFIG_FILE := configs/config.yaml

# 默认目标
all: build

# 构建HTTP和gRPC服务器
build: build-http build-grpc

# 构建HTTP服务器
build-http:
	@mkdir -p bin
	@go build -o user-service-$(HTTP_BIN) ./cmd/http
	@echo "HTTP服务器构建完成: $(HTTP_BIN)"

# 构建gRPC服务器
build-grpc:
	@mkdir -p bin
	@go build -o user-service-$(GRPC_BIN) ./cmd/grpc
	@echo "gRPC服务器构建完成: $(GRPC_BIN)"

# 生成gRPC代码
generate-grpc:
	@chmod +x $(SCRIPT_DIR)/generate_grpc.sh
	@$(SCRIPT_DIR)/generate_grpc.sh
	@echo "gRPC代码生成完成"

# 运行HTTP服务器
run-http:
	@if [ ! -f $(HTTP_BIN) ]; then \
		make build-http; \
	fi
	@echo "启动HTTP服务器..."
	@$(HTTP_BIN)

# 运行gRPC服务器
run-grpc:
	@if [ ! -f $(GRPC_BIN) ]; then \
		make build-grpc; \
	fi
	@echo "启动gRPC服务器..."
	@$(GRPC_BIN)

# 运行单元测试
test-unit:
	@go test ./test/handler/... ./test/service/... ./test/repository/... -v
	@echo "单元测试完成"

# 运行集成测试
test-integration:
	@go test -tags=integration ./test/integration/... -v
	@echo "集成测试完成"

# 运行所有测试
test: test-unit test-integration

# 格式化代码
fmt:
	@go fmt ./...
	@echo "代码格式化完成"

# 清理构建产物
clean:
	@rm -rf bin
	@echo "清理完成"

# 帮助信息
help:
	@echo "可用命令:"
	@echo "  make               - 构建HTTP和gRPC服务器"
	@echo "  make build-http    - 仅构建HTTP服务器"
	@echo "  make build-grpc    - 仅构建gRPC服务器"
	@echo "  make generate-grpc - 生成gRPC代码"
	@echo "  make run-http      - 运行HTTP服务器"
	@echo "  make run-grpc      - 运行gRPC服务器"
	@echo "  make test-unit     - 运行单元测试"
	@echo "  make test-integration - 运行集成测试"
	@echo "  make test          - 运行所有测试"
	@echo "  make fmt           - 格式化代码"
	@echo "  make clean         - 清理构建产物"
	@echo "  make help          - 显示帮助信息"

.PHONY: all build build-http build-grpc generate-grpc run-http run-grpc test-unit test-integration test fmt clean help