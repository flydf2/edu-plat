#!/bin/bash

# 测试数据库迁移脚本

# 确保脚本可执行
chmod +x $0

# 打印测试信息
echo "正在测试数据库迁移..."

# 进入项目目录
cd $(dirname $0)

# 运行迁移测试
echo "正在运行迁移测试..."
go run migrations/migrations.go test

if [ $? -eq 0 ]; then
  echo "数据库迁移测试成功!"
else
  echo "数据库迁移测试失败!"
fi