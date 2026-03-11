#!/bin/bash

echo "🕷️  启动易教网基础爬虫服务..."
echo "=================================="

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ Go环境未安装，请先安装Go"
    exit 1
fi

# 检查MySQL连接
echo "🔍 检查MySQL连接..."
if ! mysql -u root -p12345678 -e "SELECT 1" &> /dev/null; then
    echo "❌ MySQL连接失败，请检查MySQL服务是否启动"
    exit 1
fi
echo "✅ MySQL连接正常"

# 检查数据库是否存在
echo "🔍 检查数据库..."
if ! mysql -u root -p12345678 -e "USE spider_service" &> /dev/null; then
    echo "📝 数据库不存在，正在创建..."
    mysql -u root -p12345678 -e "CREATE DATABASE IF NOT EXISTS spider_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
    echo "✅ 数据库创建成功"
else
    echo "✅ 数据库已存在"
fi

# 显示当前数据库统计
echo "📊 当前数据库统计:"
mysql -u root -p12345678 spider_service -e "SELECT COUNT(*) as '教师总数' FROM teachers;" 2>/dev/null || echo "   表不存在，将自动创建"

echo ""
echo "🚀 开始运行基础爬虫..."
echo "⚠️  注意：这将爬取易教网的全部数据，可能需要较长时间"
echo ""

# 运行爬虫
go run basic_spider.go

echo ""
echo "🎯 爬虫运行完成！"
echo "📚 数据已保存到数据库，可以使用以下命令查看："
echo "   mysql -u root -p12345678 spider_service -e 'SELECT COUNT(*) FROM teachers;'"
echo "   mysql -u root -p12345678 spider_service -e 'SELECT * FROM teachers ORDER BY created_at DESC LIMIT 10;'"
