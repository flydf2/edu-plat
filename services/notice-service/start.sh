#!/bin/bash

# 启动通知服务脚本

# 确保脚本可执行
chmod +x $0

# 打印启动信息
echo "正在启动通知服务..."

# 进入项目目录
cd $(dirname $0)

# 运行数据库迁移
echo "正在运行数据库迁移..."
go run migrations/migrations.go

# 启动服务
 echo "正在启动HTTP服务..."
go run cmd/http/main.go