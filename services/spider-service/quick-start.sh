#!/bin/bash

# 爬虫服务快速启动脚本

set -e

echo "🚀 爬虫服务快速启动脚本"
echo "================================"

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker未安装，请先安装Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose未安装，请先安装Docker Compose"
    exit 1
fi

# 检查Go环境（用于本地开发）
if command -v go &> /dev/null; then
    echo "✅ Go环境已安装"
    echo "📦 安装Go依赖..."
    go mod tidy
else
    echo "⚠️  Go环境未安装，将使用Docker方式运行"
fi

# 创建必要的目录
mkdir -p logs
mkdir -p bin

echo "🐳 启动Docker服务..."
docker-compose up -d mysql

echo "⏳ 等待MySQL服务启动..."
sleep 10

echo "🗄️  初始化数据库..."
docker-compose exec mysql mysql -u root -p12345678 -e "CREATE DATABASE IF NOT EXISTS spider_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

echo "🔧 创建环境配置文件..."
if [ ! -f .env ]; then
    cp env.example .env
    echo "✅ 环境配置文件已创建，请根据需要修改 .env 文件"
else
    echo "✅ 环境配置文件已存在"
fi

echo ""
echo "🎯 选择运行方式："
echo "1) Docker方式运行（推荐）"
echo "2) 本地Go环境运行"
echo "3) 仅启动数据库服务"
read -p "请选择 (1-3): " choice

case $choice in
    1)
        echo "🐳 启动爬虫服务..."
        docker-compose up -d
        echo "✅ 服务已启动！"
        echo "📊 数据库管理界面: http://localhost:8080"
        echo "🔍 查看日志: docker-compose logs -f spider-service"
        ;;
    2)
        if command -v go &> /dev/null; then
            echo "🚀 本地启动爬虫服务..."
            go run main.go
        else
            echo "❌ Go环境未安装，无法本地运行"
            exit 1
        fi
        ;;
    3)
        echo "✅ 仅数据库服务已启动"
        echo "📊 数据库管理界面: http://localhost:8080"
        ;;
    *)
        echo "❌ 无效选择"
        exit 1
        ;;
esac

echo ""
echo "🎉 启动完成！"
echo "📚 更多信息请查看 README.md"
echo "🛠️  常用命令："
echo "   - 查看服务状态: docker-compose ps"
echo "   - 查看日志: docker-compose logs -f"
echo "   - 停止服务: docker-compose down"
echo "   - 重启服务: docker-compose restart"
