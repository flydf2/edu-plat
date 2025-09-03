#!/bin/bash

echo "🧪 测试增强的教师信息解析功能..."
echo "====================================="

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ Go环境未安装，请先安装Go"
    exit 1
fi

# 进入spider-service目录
cd "$(dirname "$0")"

# 检查HTML文件是否存在
if [ ! -f "data/info.html" ]; then
    echo "❌ HTML文件不存在: data/info.html"
    exit 1
fi

echo "📄 找到HTML文件: data/info.html"

# 编译并运行测试
echo "🔨 编译测试程序..."
go build -o test_parse eduease_spider.go

if [ $? -eq 0 ]; then
    echo "✅ 编译成功"
    echo "🚀 运行测试..."
    ./test_parse
else
    echo "❌ 编译失败"
    exit 1
fi

# 清理
rm -f test_parse

echo ""
echo "🎉 测试完成！"
