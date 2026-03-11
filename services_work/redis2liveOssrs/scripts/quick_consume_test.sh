#!/bin/bash

# 快速消费测试脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${GREEN}快速消费测试脚本${NC}"
echo "======================"

# 配置
STREAM_KEY="goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511"
ROOM_ID="10_1e76d60919da9f2b41421ff38c9d1511"
API_URL="http://localhost:8080"

echo -e "${BLUE}Stream Key:${NC} $STREAM_KEY"
echo -e "${BLUE}Room ID:${NC} $ROOM_ID"
echo ""

# 1. 检查Redis Stream
echo "1. 检查Redis Stream..."
MESSAGE_COUNT=$(redis-cli XLEN $STREAM_KEY 2>/dev/null || echo "0")
if [ "$MESSAGE_COUNT" = "0" ]; then
    echo -e "${RED}✗ Stream中没有消息或Stream不存在${NC}"
    echo "请确保Stream中有数据"
    exit 1
fi
echo -e "${GREEN}✓ Stream中有 $MESSAGE_COUNT 条消息${NC}"

# 2. 查看最新消息
echo ""
echo "2. 查看最新消息..."
echo -e "${BLUE}最新3条消息:${NC}"
redis-cli XREVRANGE $STREAM_KEY + - COUNT 3

# 3. 检查服务状态
echo ""
echo "3. 检查服务状态..."
if curl -s -f "$API_URL/health" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ 服务正在运行${NC}"
else
    echo -e "${RED}✗ 服务未运行${NC}"
    echo "请先启动服务: ./scripts/start.sh"
    exit 1
fi

# 4. 启动房间推流
echo ""
echo "4. 启动房间推流..."
START_RESPONSE=$(curl -s -X POST "$API_URL/api/v1/rooms/$ROOM_ID/start")
echo "响应: $START_RESPONSE"

if echo "$START_RESPONSE" | grep -q "successfully"; then
    echo -e "${GREEN}✓ 房间推流启动成功${NC}"
else
    echo -e "${YELLOW}⚠ 房间可能已经启动${NC}"
fi

# 5. 等待消费
echo ""
echo "5. 等待消费消息..."
echo -e "${BLUE}监控消费进度 (按Ctrl+C停止)...${NC}"

# 监控函数
monitor() {
    local start_count=$MESSAGE_COUNT
    local last_count=$MESSAGE_COUNT
    local start_time=$(date +%s)
    
    while true; do
        local current_count=$(redis-cli XLEN $STREAM_KEY 2>/dev/null || echo "0")
        local current_time=$(date +%s)
        local elapsed=$((current_time - start_time))
        
        # 计算消费进度
        local consumed=$((start_count - current_count))
        local progress=$((consumed * 100 / start_count))
        
        # 计算消费速度
        local speed=0
        if [ $elapsed -gt 0 ]; then
            speed=$((consumed / elapsed))
        fi
        
        # 显示进度
        printf "\r[%02d:%02d] 已消费: %d/%d (%d%%) 速度: %d msg/s 剩余: %d" \
            $((elapsed/60)) $((elapsed%60)) \
            $consumed $start_count $progress $speed $current_count
        
        # 如果全部消费完
        if [ "$current_count" = "0" ]; then
            echo ""
            echo -e "${GREEN}✓ 所有消息已消费完成！${NC}"
            break
        fi
        
        # 如果长时间没有消费
        if [ $elapsed -gt 60 ] && [ "$current_count" = "$last_count" ]; then
            echo ""
            echo -e "${YELLOW}⚠ 消费似乎停止了，剩余 $current_count 条消息${NC}"
            break
        fi
        
        last_count=$current_count
        sleep 1
    done
}

# 设置信号处理
cleanup() {
    echo ""
    echo -e "${YELLOW}停止监控${NC}"
    exit 0
}

trap cleanup SIGINT SIGTERM

# 开始监控
monitor

# 6. 最终检查
echo ""
echo "6. 最终检查..."
FINAL_COUNT=$(redis-cli XLEN $STREAM_KEY 2>/dev/null || echo "0")
ROOM_STATUS=$(curl -s "$API_URL/api/v1/rooms/$ROOM_ID")

echo -e "${BLUE}最终剩余消息数:${NC} $FINAL_COUNT"
echo -e "${BLUE}房间状态:${NC} $ROOM_STATUS"

if [ "$FINAL_COUNT" = "0" ]; then
    echo -e "${GREEN}🎉 测试成功！所有消息已消费完成${NC}"
else
    echo -e "${YELLOW}⚠ 还有 $FINAL_COUNT 条消息未消费${NC}"
fi
