#!/bin/bash

# 后台运行爬虫抓取全部数据

echo "🕷️  后台爬虫服务启动..."
echo "================================"

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ Go环境未安装，无法运行爬虫"
    exit 1
fi

# 进入项目目录
cd "$(dirname "$0")"

# 使用完整爬取配置
echo "🔧 使用完整爬取配置..."
cp env.full_crawl .env

# 创建日志目录
mkdir -p logs

# 生成日志文件名
LOG_FILE="logs/crawl_$(date +%Y%m%d_%H%M%S).log"
PID_FILE="logs/crawl.pid"

echo "📊 配置信息:"
echo "   📄 最大爬取页数: 100"
echo "   ⏱️  页面间延迟: 3秒"
echo "   ⏱️  教师间延迟: 2秒"
echo "   📝 日志文件: $LOG_FILE"
echo "   🆔 PID文件: $PID_FILE"
echo ""

# 检查是否已有爬虫在运行
if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if ps -p $PID > /dev/null 2>&1; then
        echo "⚠️  爬虫进程已在运行 (PID: $PID)"
        echo "   停止现有进程: kill $PID"
        echo "   查看日志: tail -f $LOG_FILE"
        exit 1
    else
        echo "🧹 清理过期的PID文件..."
        rm -f "$PID_FILE"
    fi
fi

echo "🚀 启动后台爬虫服务..."
echo "💡 提示: 爬虫将在后台运行，可以关闭终端"
echo ""

# 后台运行爬虫
nohup go run main.go > "$LOG_FILE" 2>&1 &

# 保存PID
echo $! > "$PID_FILE"

echo "✅ 爬虫已启动 (PID: $(cat $PID_FILE))"
echo "📝 日志文件: $LOG_FILE"
echo "🆔 PID文件: $PID_FILE"
echo ""
echo "🔍 常用命令:"
echo "   查看状态: ps -p $(cat $PID_FILE)"
echo "   查看日志: tail -f $LOG_FILE"
echo "   停止爬虫: kill $(cat $PID_FILE)"
echo "   查看进度: tail -n 50 $LOG_FILE"
echo ""
echo "📊 实时监控:"
echo "   watch -n 10 'tail -n 20 $LOG_FILE'"
echo ""
echo "🎉 爬虫正在后台运行，数据会自动保存到数据库！"
