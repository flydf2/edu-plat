#!/bin/bash

# 爬虫功能测试脚本

echo "🧪 爬虫功能测试脚本"
echo "=================="

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ Go环境未安装，无法运行测试"
    exit 1
fi

# 进入项目目录
cd "$(dirname "$0")"

echo "📦 安装依赖..."
go mod tidy

echo "🧪 运行单元测试..."
go test -v ./internal/spider/platforms/

echo "🔍 检查代码质量..."
if command -v golangci-lint &> /dev/null; then
    echo "运行代码检查..."
    golangci-lint run
else
    echo "⚠️  golangci-lint未安装，跳过代码检查"
fi

echo "📊 生成测试覆盖率报告..."
go test -v -coverprofile=coverage.out ./...
if [ -f coverage.out ]; then
    go tool cover -func=coverage.out
    echo "📈 覆盖率报告已生成: coverage.out"
fi

echo ""
echo "✅ 测试完成！"
echo "📚 如需运行完整爬虫，请执行: ./quick-start.sh"
