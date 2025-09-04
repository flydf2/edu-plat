#!/bin/bash

# Redis Stream 测试脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Redis Stream 兼容性测试脚本${NC}"
echo "=================================="

# 检查Redis是否运行
if ! redis-cli ping > /dev/null 2>&1; then
    echo -e "${RED}错误: Redis服务未运行${NC}"
    echo "请启动Redis服务: redis-server"
    exit 1
fi

echo -e "${GREEN}Redis服务运行正常${NC}"

# 测试房间ID
ROOM_ID="test_room_$(date +%s)"
STREAM_KEY="goredis:stream:$ROOM_ID"

echo "测试房间ID: $ROOM_ID"
echo "Stream Key: $STREAM_KEY"

# 1. 测试创建Redis Stream
echo "1. 测试创建Redis Stream..."
redis-cli XADD $STREAM_KEY * test "init" > /dev/null
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Redis Stream创建成功${NC}"
else
    echo -e "${RED}✗ Redis Stream创建失败${NC}"
    exit 1
fi

# 2. 测试创建消费者组
echo "2. 测试创建消费者组..."
redis-cli XGROUP CREATE $STREAM_KEY video_consumers 0 > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ 消费者组创建成功${NC}"
else
    echo -e "${YELLOW}⚠ 消费者组可能已存在${NC}"
fi

# 3. 测试推送视频帧数据
echo "3. 测试推送视频帧数据..."
FRAME_DATA='{"frame_id":"test_frame_1","timestamp":"2023-12-31T16:00:00Z","data":"dGVzdF9kYXRh","type":"video","codec":"h264","width":1920,"height":1080,"bitrate":2000000}'

redis-cli XADD $STREAM_KEY * frame_data "$FRAME_DATA" > /dev/null
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ 视频帧数据推送成功${NC}"
else
    echo -e "${RED}✗ 视频帧数据推送失败${NC}"
    exit 1
fi

# 4. 测试读取消息
echo "4. 测试读取消息..."
MESSAGE_COUNT=$(redis-cli XREADGROUP GROUP video_consumers consumer_1 COUNT 1 STREAMS $STREAM_KEY > | wc -l)
if [ $MESSAGE_COUNT -gt 0 ]; then
    echo -e "${GREEN}✓ 消息读取成功${NC}"
else
    echo -e "${RED}✗ 消息读取失败${NC}"
fi

# 5. 清理测试数据
echo "5. 清理测试数据..."
redis-cli DEL $STREAM_KEY > /dev/null
echo -e "${GREEN}✓ 测试数据清理完成${NC}"

echo ""
echo -e "${GREEN}Redis Stream兼容性测试完成！${NC}"
echo ""
echo "现在可以启动服务进行完整测试："
echo "1. 启动服务: ./scripts/start.sh"
echo "2. 启动房间: curl -X POST http://localhost:8080/api/v1/rooms/$ROOM_ID/start"
echo "3. 推送数据: redis-cli XADD goredis:stream:$ROOM_ID * frame_data '$FRAME_DATA'"
echo "4. 检查状态: curl http://localhost:8080/api/v1/rooms/$ROOM_ID"
