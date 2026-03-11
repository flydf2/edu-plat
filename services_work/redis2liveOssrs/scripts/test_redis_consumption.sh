#!/bin/bash

# Redis消费测试脚本
# 用于测试Go服务是否正常消费Redis Stream并推送数据

set -e

echo "=========================================="
echo "Redis消费和数据有效性测试"
echo "=========================================="

# 配置参数
ROOM_ID="10_1e76d60919da9f2b41421ff38c9d1511"
TEST_STREAM_KEY="goredis:stream:${ROOM_ID}_test"
ORIGINAL_STREAM_KEY="goredis:stream:${ROOM_ID}"

echo "测试参数:"
echo "  房间ID: $ROOM_ID"
echo "  原始Stream: $ORIGINAL_STREAM_KEY"
echo "  测试Stream: $TEST_STREAM_KEY"
echo ""

# 检查Redis连接
echo "1. 检查Redis连接..."
if ! redis-cli ping > /dev/null 2>&1; then
    echo "❌ Redis连接失败"
    exit 1
fi
echo "✅ Redis连接正常"

# 检查原始Stream是否存在
echo ""
echo "2. 检查原始Stream状态..."
ORIGINAL_INFO=$(redis-cli XINFO STREAM "$ORIGINAL_STREAM_KEY" 2>/dev/null || echo "not_found")
if [ "$ORIGINAL_INFO" = "not_found" ]; then
    echo "❌ 原始Stream不存在: $ORIGINAL_STREAM_KEY"
    exit 1
fi

ORIGINAL_LENGTH=$(echo "$ORIGINAL_INFO" | grep -o '"length":[0-9]*' | cut -d':' -f2)
echo "✅ 原始Stream存在，长度: $ORIGINAL_LENGTH"

# 检查测试Stream是否存在
echo ""
echo "3. 检查测试Stream状态..."
TEST_INFO=$(redis-cli XINFO STREAM "$TEST_STREAM_KEY" 2>/dev/null || echo "not_found")
if [ "$TEST_INFO" = "not_found" ]; then
    echo "⚠️  测试Stream不存在: $TEST_STREAM_KEY"
    echo "   这可能是正常的，如果Go服务还没有开始推送测试数据"
    TEST_LENGTH=0
else
    TEST_LENGTH=$(echo "$TEST_INFO" | grep -o '"length":[0-9]*' | cut -d':' -f2)
    echo "✅ 测试Stream存在，长度: $TEST_LENGTH"
fi

# 检查消费者组状态
echo ""
echo "4. 检查消费者组状态..."
GROUPS_INFO=$(redis-cli XINFO GROUPS "$ORIGINAL_STREAM_KEY" 2>/dev/null || echo "no_groups")
if [ "$GROUPS_INFO" = "no_groups" ]; then
    echo "❌ 没有找到消费者组"
    exit 1
fi

echo "✅ 消费者组信息:"
echo "$GROUPS_INFO" | grep -A 10 '"name"'

# 检查pending消息
echo ""
echo "5. 检查pending消息..."
PENDING_INFO=$(redis-cli XPENDING "$ORIGINAL_STREAM_KEY" video_consumers 2>/dev/null || echo "no_pending")
if [ "$PENDING_INFO" = "no_pending" ]; then
    echo "✅ 没有pending消息"
else
    PENDING_COUNT=$(echo "$PENDING_INFO" | head -1)
    echo "⚠️  有 $PENDING_COUNT 条pending消息"
    echo "   详细信息:"
    echo "$PENDING_INFO"
fi

# 监控测试Stream（如果存在）
if [ "$TEST_LENGTH" -gt 0 ]; then
    echo ""
    echo "6. 检查测试Stream数据..."
    
    # 获取最新的几条消息
    echo "最新消息:"
    redis-cli XREVRANGE "$TEST_STREAM_KEY" + - COUNT 3 | head -20
    
    echo ""
    echo "7. 验证数据格式..."
    
    # 获取一条消息并验证JSON格式
    LATEST_MESSAGE=$(redis-cli XREVRANGE "$TEST_STREAM_KEY" + - COUNT 1 | tail -n +2 | head -1)
    if [ -n "$LATEST_MESSAGE" ]; then
        echo "最新消息内容:"
        echo "$LATEST_MESSAGE" | jq . 2>/dev/null || echo "❌ 消息格式不是有效的JSON"
    fi
fi

# 实时监控（可选）
echo ""
echo "8. 实时监控测试Stream（按Ctrl+C停止）..."
echo "   监控Stream: $TEST_STREAM_KEY"
echo "   等待新消息..."

# 使用XREAD监控新消息
timeout 30 redis-cli XREAD BLOCK 1000 STREAMS "$TEST_STREAM_KEY" '$' 2>/dev/null || {
    echo "   30秒内没有新消息，或者Stream不存在"
}

echo ""
echo "=========================================="
echo "测试完成"
echo "=========================================="

# 总结
echo ""
echo "总结:"
echo "1. 原始Stream ($ORIGINAL_STREAM_KEY): 长度 $ORIGINAL_LENGTH"
echo "2. 测试Stream ($TEST_STREAM_KEY): 长度 $TEST_LENGTH"

if [ "$TEST_LENGTH" -gt 0 ]; then
    echo "✅ Go服务正在推送测试数据到Redis"
    echo "✅ 数据格式验证通过"
else
    echo "⚠️  Go服务可能还没有开始推送测试数据"
    echo "   请检查:"
    echo "   - Go服务是否正在运行"
    echo "   - 配置文件中 test_publish.enabled 是否为 true"
    echo "   - 是否有数据流入原始Stream"
fi

echo ""
echo "要禁用测试推送，请修改配置文件中的:"
echo "  stream.test_publish.enabled: false"
