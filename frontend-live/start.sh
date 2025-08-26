#!/bin/bash

# 直播客户端开发环境启动脚本

echo "🚀 启动家教平台直播客户端..."

# 检查Node.js版本
NODE_VERSION=$(node -v | cut -d'v' -f2)
MIN_VERSION="16.0.0"

if [ "$(printf '%s\n' "$MIN_VERSION" "$NODE_VERSION" | sort -V | head -n1)" != "$MIN_VERSION" ]; then
    echo "❌ 错误: 需要Node.js版本 >= $MIN_VERSION，当前版本: $NODE_VERSION"
    exit 1
fi

echo "✅ Node.js版本检查通过: $NODE_VERSION"

# 检查依赖是否已安装
if [ ! -d "node_modules" ]; then
    echo "📦 安装依赖..."
    npm install
    if [ $? -ne 0 ]; then
        echo "❌ 依赖安装失败"
        exit 1
    fi
fi

# 检查后端服务状态
echo "🔍 检查后端服务状态..."

# 检查直播服务
if curl -f http://localhost:8098/health > /dev/null 2>&1; then
    echo "✅ 直播服务 (8098) 运行正常"
else
    echo "⚠️  警告: 直播服务 (8098) 未运行"
    echo "   请先启动直播服务: cd ../services/live-service && go run cmd/http/main.go"
fi

# 检查认证/用户服务
if curl -f http://localhost:8080/health > /dev/null 2>&1; then
    echo "✅ 认证/用户服务 (8080) 运行正常"
else
    echo "⚠️  警告: 认证/用户服务 (8080) 未运行"
    echo "   请先启动相关服务"
fi

# 清理缓存 (可选)
if [ "$1" = "--clean" ]; then
    echo "🧹 清理缓存..."
    rm -rf node_modules/.vite
    rm -rf dist
fi

# 启动开发服务器
echo "🎯 启动开发服务器..."
echo "📍 访问地址: http://localhost:3001"
echo "🧪 API测试页面: http://localhost:3001/live/api-test"
echo ""

# 根据参数选择启动模式
case "$1" in
    "--debug")
        echo "🐛 调试模式启动..."
        npm run dev:debug
        ;;
    "--fast")
        echo "⚡ 快速模式启动..."
        npm run dev:fast
        ;;
    *)
        echo "🚀 正常模式启动..."
        npm run dev
        ;;
esac