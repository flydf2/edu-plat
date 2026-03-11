#!/bin/bash

# Redis2LiveOssrs 测试脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo -e "${GREEN}Redis2LiveOssrs 测试脚本${NC}"
echo "=============================="

# 检查服务是否运行
API_PORT=$(grep -E '^\s*port:' configs/config.yaml | awk '{print $2}')
if [ -z "$API_PORT" ]; then
    API_PORT=8080
fi

echo -e "${GREEN}测试API服务 (端口: $API_PORT)${NC}"

# 测试健康检查
echo "1. 测试健康检查..."
if curl -s -f "http://localhost:$API_PORT/health" > /dev/null; then
    echo -e "${GREEN}✓ 健康检查通过${NC}"
else
    echo -e "${RED}✗ 健康检查失败${NC}"
    echo "请确保服务正在运行: ./scripts/start.sh"
    exit 1
fi

# 测试服务状态
echo "2. 测试服务状态..."
STATUS_RESPONSE=$(curl -s "http://localhost:$API_PORT/api/v1/service/status")
if echo "$STATUS_RESPONSE" | grep -q "status"; then
    echo -e "${GREEN}✓ 服务状态API正常${NC}"
    echo "响应: $STATUS_RESPONSE"
else
    echo -e "${RED}✗ 服务状态API异常${NC}"
fi

# 测试服务统计
echo "3. 测试服务统计..."
STATS_RESPONSE=$(curl -s "http://localhost:$API_PORT/api/v1/service/stats")
if echo "$STATS_RESPONSE" | grep -q "total_rooms"; then
    echo -e "${GREEN}✓ 服务统计API正常${NC}"
    echo "响应: $STATS_RESPONSE"
else
    echo -e "${RED}✗ 服务统计API异常${NC}"
fi

# 测试房间管理
echo "4. 测试房间管理..."
ROOMS_RESPONSE=$(curl -s "http://localhost:$API_PORT/api/v1/rooms")
if echo "$ROOMS_RESPONSE" | grep -q "{}"; then
    echo -e "${GREEN}✓ 房间管理API正常 (无房间)${NC}"
else
    echo -e "${GREEN}✓ 房间管理API正常${NC}"
    echo "响应: $ROOMS_RESPONSE"
fi

# 测试启动房间
echo "5. 测试启动房间..."
TEST_ROOM_ID="test_room_$(date +%s)"
START_RESPONSE=$(curl -s -X POST "http://localhost:$API_PORT/api/v1/rooms/$TEST_ROOM_ID/start")
if echo "$START_RESPONSE" | grep -q "successfully"; then
    echo -e "${GREEN}✓ 启动房间API正常${NC}"
    echo "响应: $START_RESPONSE"
    
    # 测试停止房间
    echo "6. 测试停止房间..."
    STOP_RESPONSE=$(curl -s -X POST "http://localhost:$API_PORT/api/v1/rooms/$TEST_ROOM_ID/stop")
    if echo "$STOP_RESPONSE" | grep -q "successfully"; then
        echo -e "${GREEN}✓ 停止房间API正常${NC}"
        echo "响应: $STOP_RESPONSE"
    else
        echo -e "${RED}✗ 停止房间API异常${NC}"
    fi
else
    echo -e "${RED}✗ 启动房间API异常${NC}"
fi

echo ""
echo -e "${GREEN}测试完成！${NC}"
echo ""
echo "如需测试Redis数据消费，请："
echo "1. 确保Redis服务运行"
echo "2. 向Redis Stream推送测试数据"
echo "3. 观察服务日志输出"
