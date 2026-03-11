#!/bin/bash

# Redis Stream 消费测试脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo -e "${GREEN}Redis Stream 消费测试脚本${NC}"
echo "=================================="

# 从stream key中提取room_id
STREAM_KEY="goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511"
ROOM_ID="10_1e76d60919da9f2b41421ff38c9d1511"

echo -e "${BLUE}Stream Key:${NC} $STREAM_KEY"
echo -e "${BLUE}Room ID:${NC} $ROOM_ID"
echo ""

# 检查Redis是否运行
if ! redis-cli ping > /dev/null 2>&1; then
    echo -e "${RED}错误: Redis服务未运行${NC}"
    echo "请启动Redis服务: redis-server"
    exit 1
fi

echo -e "${GREEN}✓ Redis服务运行正常${NC}"

# 1. 检查Stream是否存在
echo "1. 检查Redis Stream是否存在..."
STREAM_EXISTS=$(redis-cli EXISTS $STREAM_KEY)
if [ "$STREAM_EXISTS" = "1" ]; then
    echo -e "${GREEN}✓ Redis Stream存在${NC}"
else
    echo -e "${RED}✗ Redis Stream不存在${NC}"
    echo "请确保Stream中有数据"
    exit 1
fi

# 2. 查看Stream中的消息数量
echo "2. 查看Stream中的消息数量..."
MESSAGE_COUNT=$(redis-cli XLEN $STREAM_KEY)
echo -e "${BLUE}Stream中的消息数量:${NC} $MESSAGE_COUNT"

if [ "$MESSAGE_COUNT" = "0" ]; then
    echo -e "${YELLOW}⚠ Stream中没有消息${NC}"
    echo "请先向Stream推送一些测试数据"
    exit 1
fi

# 3. 查看Stream中的最新消息
echo "3. 查看Stream中的最新消息..."
echo -e "${BLUE}最新消息:${NC}"
redis-cli XREVRANGE $STREAM_KEY + - COUNT 3

# 4. 创建消费者组（如果不存在）
echo ""
echo "4. 创建消费者组..."
redis-cli XGROUP CREATE $STREAM_KEY video_consumers 0 > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ 消费者组创建成功${NC}"
else
    echo -e "${YELLOW}⚠ 消费者组可能已存在${NC}"
fi

# 5. 启动服务（如果未运行）
echo ""
echo "5. 检查服务状态..."
API_PORT=$(grep -E '^\s*port:' configs/config.yaml | awk '{print $2}')
if [ -z "$API_PORT" ]; then
    API_PORT=8080
fi

if curl -s -f "http://localhost:$API_PORT/health" > /dev/null; then
    echo -e "${GREEN}✓ 服务正在运行${NC}"
    SERVICE_RUNNING=true
else
    echo -e "${YELLOW}⚠ 服务未运行，正在启动...${NC}"
    SERVICE_RUNNING=false
    
    # 启动服务
    echo "启动服务..."
    nohup ./bin/redis2liveOssrs > logs/test_consume.log 2>&1 &
    SERVICE_PID=$!
    echo "服务PID: $SERVICE_PID"
    
    # 等待服务启动
    echo "等待服务启动..."
    for i in {1..10}; do
        if curl -s -f "http://localhost:$API_PORT/health" > /dev/null; then
            echo -e "${GREEN}✓ 服务启动成功${NC}"
            SERVICE_RUNNING=true
            break
        fi
        echo "等待中... ($i/10)"
        sleep 2
    done
    
    if [ "$SERVICE_RUNNING" = "false" ]; then
        echo -e "${RED}✗ 服务启动失败${NC}"
        exit 1
    fi
fi

# 6. 启动房间推流
echo ""
echo "6. 启动房间推流..."
START_RESPONSE=$(curl -s -X POST "http://localhost:$API_PORT/api/v1/rooms/$ROOM_ID/start")
echo "启动响应: $START_RESPONSE"

if echo "$START_RESPONSE" | grep -q "successfully"; then
    echo -e "${GREEN}✓ 房间推流启动成功${NC}"
else
    echo -e "${YELLOW}⚠ 房间推流可能已经启动或启动失败${NC}"
fi

# 7. 检查房间状态
echo ""
echo "7. 检查房间状态..."
ROOM_STATUS=$(curl -s "http://localhost:$API_PORT/api/v1/rooms/$ROOM_ID")
echo "房间状态: $ROOM_STATUS"

# 8. 监控消费情况
echo ""
echo "8. 监控消费情况..."
echo -e "${BLUE}开始监控消费，按Ctrl+C停止...${NC}"

# 创建监控函数
monitor_consumption() {
    local start_time=$(date +%s)
    local last_count=0
    
    while true; do
        # 检查服务状态
        if ! curl -s -f "http://localhost:$API_PORT/health" > /dev/null; then
            echo -e "${RED}服务已停止${NC}"
            break
        fi
        
        # 获取当前时间
        local current_time=$(date +%s)
        local elapsed=$((current_time - start_time))
        
        # 获取Stream中的消息数量
        local current_count=$(redis-cli XLEN $STREAM_KEY)
        
        # 计算消费速度
        local consumed=$((last_count - current_count))
        if [ $last_count -gt 0 ] && [ $consumed -gt 0 ]; then
            echo "[$(date '+%H:%M:%S')] 消费了 $consumed 条消息，剩余 $current_count 条消息"
        elif [ $elapsed -gt 0 ] && [ $((elapsed % 10)) -eq 0 ]; then
            echo "[$(date '+%H:%M:%S')] 监控中... 剩余消息: $current_count"
        fi
        
        last_count=$current_count
        
        # 如果消息全部消费完
        if [ "$current_count" = "0" ]; then
            echo -e "${GREEN}✓ 所有消息已消费完成${NC}"
            break
        fi
        
        sleep 2
    done
}

# 设置信号处理
cleanup() {
    echo ""
    echo -e "${YELLOW}停止监控...${NC}"
    
    # 如果是我们启动的服务，则停止它
    if [ "$SERVICE_RUNNING" = "false" ] && [ ! -z "$SERVICE_PID" ]; then
        echo "停止服务 (PID: $SERVICE_PID)..."
        kill $SERVICE_PID 2>/dev/null || true
    fi
    
    exit 0
}

trap cleanup SIGINT SIGTERM

# 开始监控
monitor_consumption

# 9. 最终状态检查
echo ""
echo "9. 最终状态检查..."
FINAL_COUNT=$(redis-cli XLEN $STREAM_KEY)
echo -e "${BLUE}最终剩余消息数:${NC} $FINAL_COUNT"

if [ "$FINAL_COUNT" = "0" ]; then
    echo -e "${GREEN}✓ 所有消息已成功消费${NC}"
else
    echo -e "${YELLOW}⚠ 还有 $FINAL_COUNT 条消息未消费${NC}"
fi

# 10. 显示服务统计
echo ""
echo "10. 服务统计信息..."
STATS_RESPONSE=$(curl -s "http://localhost:$API_PORT/api/v1/service/stats")
echo "服务统计: $STATS_RESPONSE"

echo ""
echo -e "${GREEN}消费测试完成！${NC}"
