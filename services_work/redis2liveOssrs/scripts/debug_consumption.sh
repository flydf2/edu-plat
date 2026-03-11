#!/bin/bash

# Redis消费调试脚本
# 用于调试Go服务消费Redis数据的过程

set -e

echo "=========================================="
echo "Redis消费调试脚本"
echo "=========================================="

# 配置参数
ROOM_ID="10_1e76d60919da9f2b41421ff38c9d1511"
STREAM_KEY="goredis:stream:${ROOM_ID}"
CONSUMER_GROUP="video_consumers"
CONSUMER_NAME="consumer_1"

echo "调试参数:"
echo "  房间ID: $ROOM_ID"
echo "  Stream Key: $STREAM_KEY"
echo "  消费者组: $CONSUMER_GROUP"
echo "  消费者名称: $CONSUMER_NAME"
echo ""

# 检查Redis连接
echo "1. 检查Redis连接..."
if ! redis-cli ping > /dev/null 2>&1; then
    echo "❌ Redis连接失败"
    exit 1
fi
echo "✅ Redis连接正常"

# 检查Stream状态
echo ""
echo "2. 检查Stream状态..."
STREAM_INFO=$(redis-cli XINFO STREAM "$STREAM_KEY")
STREAM_LENGTH=$(echo "$STREAM_INFO" | grep -o '"length":[0-9]*' | cut -d':' -f2)
echo "✅ Stream长度: $STREAM_LENGTH"

# 检查消费者组状态
echo ""
echo "3. 检查消费者组状态..."
GROUPS_INFO=$(redis-cli XINFO GROUPS "$STREAM_KEY")
echo "消费者组信息:"
echo "$GROUPS_INFO"

# 检查消费者状态
echo ""
echo "4. 检查消费者状态..."
CONSUMERS_INFO=$(redis-cli XINFO CONSUMERS "$STREAM_KEY" "$CONSUMER_GROUP")
echo "消费者信息:"
echo "$CONSUMERS_INFO"

# 检查pending消息
echo ""
echo "5. 检查pending消息..."
PENDING_INFO=$(redis-cli XPENDING "$STREAM_KEY" "$CONSUMER_GROUP")
echo "Pending信息:"
echo "$PENDING_INFO"

# 如果有pending消息，显示详细信息
PENDING_COUNT=$(echo "$PENDING_INFO" | head -1 | awk '{print $1}')
if [ "$PENDING_COUNT" -gt 0 ]; then
    echo ""
    echo "Pending消息详情:"
    redis-cli XPENDING "$STREAM_KEY" "$CONSUMER_GROUP" - + 10
fi

# 检查Go服务进程
echo ""
echo "6. 检查Go服务进程..."
GO_PROCESSES=$(ps aux | grep "go run\|redis2liveOssrs" | grep -v grep)
if [ -n "$GO_PROCESSES" ]; then
    echo "✅ Go服务正在运行:"
    echo "$GO_PROCESSES"
else
    echo "❌ Go服务未运行"
fi

# 检查OSSRS服务状态
echo ""
echo "7. 检查OSSRS服务状态..."
if curl -s http://localhost:1985/api/v1/streams > /dev/null 2>&1; then
    echo "✅ OSSRS API可访问"
    echo "活跃流:"
    curl -s http://localhost:1985/api/v1/streams | jq '.streams[] | {id: .id, name: .name, video: .video, audio: .audio}' 2>/dev/null || echo "无法解析JSON"
else
    echo "❌ OSSRS API不可访问"
fi

# 检查录制目录
echo ""
echo "8. 检查录制目录..."
RECORD_DIR="/System/Volumes/Data/webcode/service-edt-plat/services/live-service/objs/nginx/html/record"
if [ -d "$RECORD_DIR" ]; then
    echo "✅ 录制目录存在: $RECORD_DIR"
    echo "录制文件:"
    find "$RECORD_DIR" -name "*.flv" -mtime -1 -exec ls -lh {} \; 2>/dev/null || echo "无录制文件"
else
    echo "❌ 录制目录不存在: $RECORD_DIR"
fi

# 检查最近的日志
echo ""
echo "9. 检查最近的日志..."
LOG_DIR="./logs"
if [ -d "$LOG_DIR" ]; then
    echo "✅ 日志目录存在: $LOG_DIR"
    echo "最近的日志文件:"
    ls -la "$LOG_DIR"/*.log 2>/dev/null | head -5 || echo "无日志文件"
    
    # 显示最近的错误日志
    if [ -f "$LOG_DIR/app.log" ]; then
        echo ""
        echo "最近的错误日志:"
        tail -20 "$LOG_DIR/app.log" | grep -i error || echo "无错误日志"
    fi
else
    echo "❌ 日志目录不存在: $LOG_DIR"
fi

# 模拟消费一条消息
echo ""
echo "10. 模拟消费一条消息..."
echo "尝试从Stream读取一条消息..."

# 使用XREAD读取一条消息
MESSAGE=$(redis-cli XREAD STREAMS "$STREAM_KEY" "$" COUNT 1 2>/dev/null || echo "no_message")

if [ "$MESSAGE" != "no_message" ] && [ -n "$MESSAGE" ]; then
    echo "✅ 成功读取到消息"
    echo "消息内容:"
    echo "$MESSAGE" | head -10
else
    echo "❌ 无法读取消息或Stream为空"
fi

# 检查数据格式
echo ""
echo "11. 检查数据格式..."
LATEST_MESSAGE=$(redis-cli XREVRANGE "$STREAM_KEY" + - COUNT 1)
if [ -n "$LATEST_MESSAGE" ]; then
    echo "✅ 获取到最新消息"
    
    # 提取frame_data
    FRAME_DATA=$(echo "$LATEST_MESSAGE" | grep -A 1 "frame_data" | tail -1)
    
    if [ -n "$FRAME_DATA" ]; then
        echo "✅ 找到frame_data字段"
        
        # 检查JSON格式
        if echo "$FRAME_DATA" | jq . > /dev/null 2>&1; then
            echo "✅ JSON格式有效"
            
            # 提取关键信息
            FRAME_ID=$(echo "$FRAME_DATA" | jq -r '.frame_id')
            TYPE=$(echo "$FRAME_DATA" | jq -r '.type')
            DATA_LENGTH=$(echo "$FRAME_DATA" | jq -r '.data | length')
            
            echo "  Frame ID: $FRAME_ID"
            echo "  Type: $TYPE"
            echo "  Data Length: $DATA_LENGTH bytes"
            
            if [ "$DATA_LENGTH" -gt 0 ]; then
                echo "✅ 数据不为空"
            else
                echo "❌ 数据为空"
            fi
        else
            echo "❌ JSON格式无效"
        fi
    else
        echo "❌ 未找到frame_data字段"
    fi
else
    echo "❌ 无法获取最新消息"
fi

echo ""
echo "=========================================="
echo "调试完成"
echo "=========================================="

# 总结和建议
echo ""
echo "总结和建议:"
echo "1. 如果Go服务未运行，请启动服务"
echo "2. 如果有pending消息，可能需要清理或重启消费者"
echo "3. 如果数据格式异常，请检查写入端"
echo "4. 如果OSSRS不可访问，请检查OSSRS服务状态"
echo "5. 如果录制目录为空，请检查OSSRS配置和权限"
