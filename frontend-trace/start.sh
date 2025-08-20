#!/bin/bash

echo "🚀 Trace Service 前端系统启动脚本"
echo "=================================="

# 检查Node.js版本
echo "📋 检查环境..."
if ! command -v node &> /dev/null; then
    echo "❌ 错误: 未找到Node.js，请先安装Node.js 18+"
    exit 1
fi

NODE_VERSION=$(node -v | cut -d'v' -f2 | cut -d'.' -f1)
if [ "$NODE_VERSION" -lt 18 ]; then
    echo "❌ 错误: Node.js版本过低，需要18+，当前版本: $(node -v)"
    exit 1
fi

echo "✅ Node.js版本: $(node -v)"

# 检查npm
if ! command -v npm &> /dev/null; then
    echo "❌ 错误: 未找到npm，请先安装npm"
    exit 1
fi

echo "✅ npm版本: $(npm -v)"

# 检查是否已安装依赖
if [ ! -d "node_modules" ]; then
    echo "📦 安装依赖..."
    npm install
    if [ $? -ne 0 ]; then
        echo "❌ 依赖安装失败"
        exit 1
    fi
    echo "✅ 依赖安装完成"
else
    echo "✅ 依赖已安装"
fi

# 检查环境配置文件
if [ ! -f ".env" ]; then
    echo "⚙️  创建环境配置文件..."
    if [ -f "env.example" ]; then
        cp env.example .env
        echo "✅ 环境配置文件已创建，请根据需要修改.env文件"
    else
        echo "⚠️  警告: 未找到env.example文件，请手动创建.env文件"
    fi
else
    echo "✅ 环境配置文件已存在"
fi

# 启动开发服务器
echo "🌐 启动开发服务器..."
echo "📍 访问地址: http://localhost:3000"
echo "🔄 按 Ctrl+C 停止服务器"
echo ""

npm run dev
