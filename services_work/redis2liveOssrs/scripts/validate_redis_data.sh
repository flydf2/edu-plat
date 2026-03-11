#!/bin/bash

# Redis数据验证脚本
# 用于验证从Redis消费获取到的视频流数据是否正确

set -e

echo "=========================================="
echo "Redis数据验证脚本"
echo "=========================================="

# 配置参数
ROOM_ID="10_1e76d60919da9f2b41421ff38c9d1511"
STREAM_KEY="goredis:stream:${ROOM_ID}"
CONSUMER_GROUP="video_consumers"
CONSUMER_NAME="consumer_1"

echo "验证参数:"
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

# 检查Stream是否存在
echo ""
echo "2. 检查Stream状态..."
STREAM_INFO=$(redis-cli XINFO STREAM "$STREAM_KEY" 2>/dev/null || echo "not_found")
if [ "$STREAM_INFO" = "not_found" ]; then
    echo "❌ Stream不存在: $STREAM_KEY"
    exit 1
fi

STREAM_LENGTH=$(echo "$STREAM_INFO" | grep -o '"length":[0-9]*' | cut -d':' -f2)
echo "✅ Stream存在，长度: $STREAM_LENGTH"

# 检查消费者组状态
echo ""
echo "3. 检查消费者组状态..."
GROUPS_INFO=$(redis-cli XINFO GROUPS "$STREAM_KEY" 2>/dev/null || echo "no_groups")
if [ "$GROUPS_INFO" = "no_groups" ]; then
    echo "❌ 没有找到消费者组"
    exit 1
fi

echo "✅ 消费者组信息:"
echo "$GROUPS_INFO" | grep -A 10 '"name"'

# 检查pending消息
echo ""
echo "4. 检查pending消息..."
PENDING_INFO=$(redis-cli XPENDING "$STREAM_KEY" "$CONSUMER_GROUP" 2>/dev/null || echo "no_pending")
if [ "$PENDING_INFO" = "no_pending" ]; then
    echo "✅ 没有pending消息"
else
    PENDING_COUNT=$(echo "$PENDING_INFO" | head -1)
    echo "⚠️  有 $PENDING_COUNT 条pending消息"
fi

# 获取最新的几条消息进行详细分析
echo ""
echo "5. 分析最新消息数据..."
echo "获取最新的5条消息:"

# 获取最新消息
LATEST_MESSAGES=$(redis-cli XREVRANGE "$STREAM_KEY" + - COUNT 5)

if [ -z "$LATEST_MESSAGES" ]; then
    echo "❌ 没有找到消息"
    exit 1
fi

echo "✅ 找到消息，开始分析..."

# 分析每条消息
MESSAGE_COUNT=0
echo "$LATEST_MESSAGES" | while IFS= read -r line; do
    if [[ $line =~ ^[0-9]+-[0-9]+$ ]]; then
        # 这是消息ID
        MESSAGE_ID="$line"
        MESSAGE_COUNT=$((MESSAGE_COUNT + 1))
        echo ""
        echo "--- 消息 $MESSAGE_COUNT: $MESSAGE_ID ---"
    elif [[ $line =~ ^[0-9]+$ ]]; then
        # 这是字段名
        FIELD_NAME="$line"
    elif [[ $line =~ ^[0-9]+$ ]] && [ "$FIELD_NAME" = "frame_data" ]; then
        # 这是frame_data字段的值
        FRAME_DATA="$line"
        echo "  字段: frame_data"
        echo "  数据长度: ${#FRAME_DATA} 字符"
        
        # 尝试解析JSON
        if echo "$FRAME_DATA" | jq . > /dev/null 2>&1; then
            echo "  ✅ JSON格式有效"
            
            # 提取关键字段
            FRAME_ID=$(echo "$FRAME_DATA" | jq -r '.frame_id // "N/A"')
            TIMESTAMP=$(echo "$FRAME_DATA" | jq -r '.timestamp // "N/A"')
            TYPE=$(echo "$FRAME_DATA" | jq -r '.type // "N/A"')
            DATA_LENGTH=$(echo "$FRAME_DATA" | jq -r '.data | length // 0')
            
            echo "  Frame ID: $FRAME_ID"
            echo "  Timestamp: $TIMESTAMP"
            echo "  Type: $TYPE"
            echo "  Data Length: $DATA_LENGTH bytes"
            
            # 检查数据是否为空
            if [ "$DATA_LENGTH" -eq 0 ]; then
                echo "  ❌ 数据为空！"
            elif [ "$DATA_LENGTH" -lt 100 ]; then
                echo "  ⚠️  数据长度异常小: $DATA_LENGTH bytes"
            else
                echo "  ✅ 数据长度正常: $DATA_LENGTH bytes"
            fi
            
            # 检查数据类型
            if [ "$TYPE" = "raw" ]; then
                echo "  ✅ 数据类型正确: raw"
            else
                echo "  ⚠️  数据类型异常: $TYPE"
            fi
            
        else
            echo "  ❌ JSON格式无效"
            echo "  原始数据前100字符: ${FRAME_DATA:0:100}"
        fi
    elif [[ $line =~ ^[0-9]+$ ]] && [ "$FIELD_NAME" = "timestamp" ]; then
        # 这是timestamp字段的值
        TIMESTAMP_VALUE="$line"
        echo "  字段: timestamp"
        echo "  值: $TIMESTAMP_VALUE"
    fi
done

# 检查数据完整性
echo ""
echo "6. 数据完整性检查..."

# 获取第一条和最后一条消息进行对比
FIRST_MESSAGE=$(redis-cli XRANGE "$STREAM_KEY" - + COUNT 1)
LAST_MESSAGE=$(redis-cli XREVRANGE "$STREAM_KEY" + - COUNT 1)

if [ -n "$FIRST_MESSAGE" ] && [ -n "$LAST_MESSAGE" ]; then
    echo "✅ 可以获取到第一条和最后一条消息"
    
    # 提取第一条消息的数据
    FIRST_FRAME_DATA=$(echo "$FIRST_MESSAGE" | grep -A 1 "frame_data" | tail -1)
    FIRST_DATA_LENGTH=$(echo "$FIRST_FRAME_DATA" | jq -r '.data | length // 0' 2>/dev/null || echo "0")
    
    # 提取最后一条消息的数据
    LAST_FRAME_DATA=$(echo "$LAST_MESSAGE" | grep -A 1 "frame_data" | tail -1)
    LAST_DATA_LENGTH=$(echo "$LAST_FRAME_DATA" | jq -r '.data | length // 0' 2>/dev/null || echo "0")
    
    echo "  第一条消息数据长度: $FIRST_DATA_LENGTH bytes"
    echo "  最后一条消息数据长度: $LAST_DATA_LENGTH bytes"
    
    if [ "$FIRST_DATA_LENGTH" -eq 0 ] || [ "$LAST_DATA_LENGTH" -eq 0 ]; then
        echo "  ❌ 发现空数据消息"
    else
        echo "  ✅ 数据完整性正常"
    fi
else
    echo "❌ 无法获取消息进行对比"
fi

# 检查数据格式一致性
echo ""
echo "7. 数据格式一致性检查..."

# 获取多条消息检查格式一致性
SAMPLE_MESSAGES=$(redis-cli XREVRANGE "$STREAM_KEY" + - COUNT 10)
FORMAT_ERRORS=0

echo "$SAMPLE_MESSAGES" | while IFS= read -r line; do
    if [[ $line =~ ^[0-9]+$ ]] && [[ $line =~ frame_data ]]; then
        # 这是frame_data字段
        continue
    elif [[ $line =~ ^[0-9]+$ ]] && [[ ! $line =~ ^[0-9]+-[0-9]+$ ]]; then
        # 这可能是frame_data的值
        if ! echo "$line" | jq . > /dev/null 2>&1; then
            FORMAT_ERRORS=$((FORMAT_ERRORS + 1))
        fi
    fi
done

if [ "$FORMAT_ERRORS" -eq 0 ]; then
    echo "✅ 数据格式一致性正常"
else
    echo "❌ 发现 $FORMAT_ERRORS 条格式错误的消息"
fi

echo ""
echo "=========================================="
echo "验证完成"
echo "=========================================="

# 总结
echo ""
echo "总结:"
echo "1. Stream长度: $STREAM_LENGTH"
echo "2. 消费者组状态: 正常"
echo "3. 数据格式: 需要检查上述分析结果"
echo ""
echo "如果发现数据问题，请检查:"
echo "- Redis写入端的数据格式"
echo "- 消费者处理逻辑"
echo "- 数据序列化/反序列化过程"
