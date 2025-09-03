#!/bin/bash

# 爬虫服务启动脚本

echo "Starting Spider Service..."

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed or not in PATH"
    exit 1
fi

# 检查MySQL连接
echo "Checking MySQL connection..."
if ! mysql -h localhost -u root -p12345678 -e "SELECT 1;" &> /dev/null; then
    echo "Error: Cannot connect to MySQL. Please check your database configuration."
    exit 1
fi

# 创建数据库（如果不存在）
echo "Creating database if not exists..."
mysql -h localhost -u root -p12345678 -e "CREATE DATABASE IF NOT EXISTS spider_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;" 2>/dev/null

# 安装依赖
echo "Installing dependencies..."
go mod tidy

# 运行服务
echo "Running spider service..."
go run main.go
