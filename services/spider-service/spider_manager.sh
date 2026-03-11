#!/bin/bash

# 爬虫管理脚本

PID_FILE="logs/crawl.pid"
LOG_DIR="logs"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 显示帮助信息
show_help() {
    echo "🕷️  爬虫管理脚本"
    echo "================================"
    echo "用法: $0 [命令]"
    echo ""
    echo "命令:"
    echo "  start     启动爬虫 (前台运行)"
    echo "  start-bg  启动爬虫 (后台运行)"
    echo "  stop      停止爬虫"
    echo "  status    查看爬虫状态"
    echo "  logs      查看最新日志"
    echo "  monitor   实时监控日志"
    echo "  stats     查看数据库统计"
    echo "  config    查看当前配置"
    echo "  help      显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 start-bg    # 后台启动爬虫"
    echo "  $0 status      # 查看状态"
    echo "  $0 logs        # 查看日志"
    echo "  $0 stop        # 停止爬虫"
}

# 检查爬虫是否运行
check_status() {
    if [ ! -f "$PID_FILE" ]; then
        return 1
    fi
    
    PID=$(cat "$PID_FILE" 2>/dev/null)
    if [ -z "$PID" ] || ! ps -p $PID > /dev/null 2>&1; then
        return 1
    fi
    
    return 0
}

# 启动爬虫 (前台)
start_spider() {
    echo "🚀 启动爬虫 (前台运行)..."
    
    if check_status; then
        echo -e "${YELLOW}⚠️  爬虫已在运行 (PID: $(cat $PID_FILE))${NC}"
        return 1
    fi
    
    # 使用完整爬取配置
    cp env.full_crawl .env
    
    echo "🔧 配置已更新为完整爬取模式"
    echo "📊 最大页数: 100, 页面延迟: 3秒, 教师延迟: 2秒"
    echo ""
    
    go run main.go
}

# 启动爬虫 (后台)
start_spider_bg() {
    echo "🚀 启动爬虫 (后台运行)..."
    
    if check_status; then
        echo -e "${YELLOW}⚠️  爬虫已在运行 (PID: $(cat $PID_FILE))${NC}"
        return 1
    fi
    
    # 创建日志目录
    mkdir -p "$LOG_DIR"
    
    # 生成日志文件名
    LOG_FILE="$LOG_DIR/crawl_$(date +%Y%m%d_%H%M%S).log"
    
    # 使用完整爬取配置
    cp env.full_crawl .env
    
    echo "🔧 配置已更新为完整爬取模式"
    echo "📝 日志文件: $LOG_FILE"
    echo ""
    
    # 后台运行
    nohup go run main.go > "$LOG_FILE" 2>&1 &
    
    # 保存PID
    echo $! > "$PID_FILE"
    
    echo -e "${GREEN}✅ 爬虫已启动 (PID: $(cat $PID_FILE))${NC}"
    echo "📝 日志文件: $LOG_FILE"
    echo "🔍 查看状态: $0 status"
    echo "📊 查看日志: $0 logs"
}

# 停止爬虫
stop_spider() {
    echo "🛑 停止爬虫..."
    
    if ! check_status; then
        echo -e "${YELLOW}⚠️  爬虫未在运行${NC}"
        return 1
    fi
    
    PID=$(cat "$PID_FILE")
    echo "正在停止进程 PID: $PID..."
    
    kill $PID
    
    # 等待进程结束
    for i in {1..10}; do
        if ! ps -p $PID > /dev/null 2>&1; then
            break
        fi
        echo "等待进程结束... ($i/10)"
        sleep 1
    done
    
    # 强制终止
    if ps -p $PID > /dev/null 2>&1; then
        echo "强制终止进程..."
        kill -9 $PID
    fi
    
    # 清理PID文件
    rm -f "$PID_FILE"
    
    echo -e "${GREEN}✅ 爬虫已停止${NC}"
}

# 查看状态
show_status() {
    echo "📊 爬虫状态检查..."
    echo "================================"
    
    if check_status; then
        PID=$(cat "$PID_FILE")
        echo -e "${GREEN}✅ 爬虫正在运行${NC}"
        echo "   PID: $PID"
        echo "   PID文件: $PID_FILE"
        
        # 显示进程信息
        echo ""
        echo "📋 进程信息:"
        ps -p $PID -o pid,ppid,cmd,etime,pcpu,pmem
        
        # 显示最新日志
        echo ""
        echo "📝 最新日志 (最后10行):"
        if [ -d "$LOG_DIR" ]; then
            LATEST_LOG=$(ls -t "$LOG_DIR"/crawl_*.log 2>/dev/null | head -1)
            if [ -n "$LATEST_LOG" ]; then
                tail -n 10 "$LATEST_LOG"
            else
                echo "   未找到日志文件"
            fi
        fi
    else
        echo -e "${RED}❌ 爬虫未在运行${NC}"
        
        # 检查PID文件
        if [ -f "$PID_FILE" ]; then
            echo "   ⚠️  发现过期的PID文件: $PID_FILE"
            echo "   💡 建议清理: rm $PID_FILE"
        fi
    fi
}

# 查看日志
show_logs() {
    echo "📝 查看爬虫日志..."
    echo "================================"
    
    if [ ! -d "$LOG_DIR" ]; then
        echo "❌ 日志目录不存在"
        return 1
    fi
    
    LATEST_LOG=$(ls -t "$LOG_DIR"/crawl_*.log 2>/dev/null | head -1)
    if [ -z "$LATEST_LOG" ]; then
        echo "❌ 未找到日志文件"
        return 1
    fi
    
    echo "📋 日志文件: $LATEST_LOG"
    echo "📊 文件大小: $(du -h "$LATEST_LOG" | cut -f1)"
    echo "🕐 最后修改: $(stat -f "%Sm" "$LATEST_LOG")"
    echo ""
    echo "📝 最新日志内容 (最后50行):"
    echo "================================"
    tail -n 50 "$LATEST_LOG"
}

# 实时监控
monitor_logs() {
    echo "📊 实时监控爬虫日志..."
    echo "================================"
    
    if [ ! -d "$LOG_DIR" ]; then
        echo "❌ 日志目录不存在"
        return 1
    fi
    
    LATEST_LOG=$(ls -t "$LOG_DIR"/crawl_*.log 2>/dev/null | head -1)
    if [ -z "$LATEST_LOG" ]; then
        echo "❌ 未找到日志文件"
        return 1
    fi
    
    echo "📋 监控日志文件: $LATEST_LOG"
    echo "💡 按 Ctrl+C 停止监控"
    echo "================================"
    
    tail -f "$LATEST_LOG"
}

# 查看数据库统计
show_stats() {
    echo "📊 数据库统计信息..."
    echo "================================"
    
    if ! command -v mysql &> /dev/null; then
        echo "❌ MySQL客户端未安装"
        return 1
    fi
    
    echo "👨‍🏫 教师信息统计:"
    mysql -u root -p12345678 spider_service -e "
    SELECT 
        COUNT(*) as total_teachers,
        COUNT(CASE WHEN gender = '男' THEN 1 END) as male_count,
        COUNT(CASE WHEN gender = '女' THEN 1 END) as female_count,
        COUNT(CASE WHEN university IS NOT NULL AND university != '' THEN 1 END) as with_university,
        COUNT(CASE WHEN salary IS NOT NULL AND salary != '' THEN 1 END) as with_salary
    FROM teachers;
    "
    
    echo ""
    echo "📅 最近爬取的教师:"
    mysql -u root -p12345678 spider_service -e "
    SELECT platform_id, name, gender, university, major, created_at 
    FROM teachers 
    ORDER BY created_at DESC 
    LIMIT 10;
    "
}

# 查看配置
show_config() {
    echo "🔧 当前爬虫配置..."
    echo "================================"
    
    if [ -f .env ]; then
        echo "📋 环境配置文件 (.env):"
        cat .env
    else
        echo "❌ 环境配置文件不存在"
    fi
    
    echo ""
    echo "📋 完整爬取配置 (env.full_crawl):"
    if [ -f env.full_crawl ]; then
        cat env.full_crawl
    else
        echo "❌ 完整爬取配置文件不存在"
    fi
}

# 主函数
main() {
    case "${1:-help}" in
        start)
            start_spider
            ;;
        start-bg)
            start_spider_bg
            ;;
        stop)
            stop_spider
            ;;
        status)
            show_status
            ;;
        logs)
            show_logs
            ;;
        monitor)
            monitor_logs
            ;;
        stats)
            show_stats
            ;;
        config)
            show_config
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            echo -e "${RED}❌ 未知命令: $1${NC}"
            echo ""
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"
