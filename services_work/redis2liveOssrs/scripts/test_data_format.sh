#!/bin/bash

# 数据格式测试脚本
# 用于验证Redis数据和FFmpeg参数的正确性

set -e

echo "=========================================="
echo "数据格式测试脚本"
echo "=========================================="

# 配置参数
ROOM_ID="10_1e76d60919da9f2b41421ff38c9d1511"
STREAM_KEY="goredis:stream:${ROOM_ID}"

echo "测试参数:"
echo "  房间ID: $ROOM_ID"
echo "  Stream Key: $STREAM_KEY"
echo ""

# 1. 获取Redis中的最新消息
echo "1. 获取Redis中的最新消息..."
LATEST_MESSAGE=$(redis-cli XREVRANGE "$STREAM_KEY" + - COUNT 1)

if [ -z "$LATEST_MESSAGE" ]; then
    echo "❌ 无法获取最新消息"
    exit 1
fi

echo "✅ 成功获取最新消息"

# 2. 提取frame_data
echo ""
echo "2. 提取frame_data..."
FRAME_DATA=$(echo "$LATEST_MESSAGE" | grep -A 1 "frame_data" | tail -1)

if [ -z "$FRAME_DATA" ]; then
    echo "❌ 未找到frame_data字段"
    exit 1
fi

echo "✅ 找到frame_data字段"

# 3. 解析JSON并提取数据
echo ""
echo "3. 解析JSON数据..."
FRAME_ID=$(echo "$FRAME_DATA" | jq -r '.frame_id')
TYPE=$(echo "$FRAME_DATA" | jq -r '.type')
DATA_BASE64=$(echo "$FRAME_DATA" | jq -r '.data')

echo "  Frame ID: $FRAME_ID"
echo "  Type: $TYPE"
echo "  Data Length: ${#DATA_BASE64} characters (base64)"

# 4. 解码base64数据
echo ""
echo "4. 解码base64数据..."
echo "$DATA_BASE64" | base64 -d > /tmp/test_frame.h264

DATA_SIZE=$(wc -c < /tmp/test_frame.h264)
echo "✅ 解码完成，数据大小: $DATA_SIZE bytes"

# 5. 分析H.264数据
echo ""
echo "5. 分析H.264数据..."

# 检查文件头
echo "  文件头信息:"
hexdump -C /tmp/test_frame.h264 | head -3

# 检查NAL单元
echo ""
echo "  NAL单元分析:"
# 查找NAL单元起始码 (0x00000001 或 0x000001)
NAL_COUNT=$(grep -aob $'\x00\x00\x00\x01' /tmp/test_frame.h264 | wc -l)
NAL_COUNT_SHORT=$(grep -aob $'\x00\x00\x01' /tmp/test_frame.h264 | wc -l)

echo "    长起始码 (0x00000001): $NAL_COUNT 个"
echo "    短起始码 (0x000001): $NAL_COUNT_SHORT 个"

# 分析第一个NAL单元
echo ""
echo "  第一个NAL单元分析:"
# 查找第一个NAL单元
FIRST_NAL_OFFSET=$(grep -aob $'\x00\x00\x00\x01' /tmp/test_frame.h264 | head -1 | cut -d: -f1)
if [ -n "$FIRST_NAL_OFFSET" ]; then
    # 提取NAL单元类型
    NAL_TYPE_OFFSET=$((FIRST_NAL_OFFSET + 4))
    NAL_TYPE=$(dd if=/tmp/test_frame.h264 bs=1 skip=$NAL_TYPE_OFFSET count=1 2>/dev/null | od -An -tx1 | tr -d ' ')
    echo "    第一个NAL单元类型: 0x$NAL_TYPE"
    
    # 根据NAL类型判断帧类型
    case "$NAL_TYPE" in
        "25"|"26"|"27"|"28"|"29"|"30"|"31"|"32"|"33"|"34"|"35"|"36"|"37"|"38"|"39"|"40"|"41"|"42"|"43"|"44"|"45"|"46"|"47"|"48"|"49"|"50"|"51"|"52"|"53"|"54"|"55"|"56"|"57"|"58"|"59"|"60"|"61"|"62"|"63")
            echo "    帧类型: I帧 (关键帧)"
            ;;
        "1"|"2"|"3"|"4"|"5"|"6"|"7"|"8"|"9"|"10"|"11"|"12"|"13"|"14"|"15"|"16"|"17"|"18"|"19"|"20"|"21"|"22"|"23"|"24")
            echo "    帧类型: P帧或B帧 (非关键帧)"
            ;;
        "7")
            echo "    帧类型: SPS (序列参数集)"
            ;;
        "8")
            echo "    帧类型: PPS (图像参数集)"
            ;;
        *)
            echo "    帧类型: 未知 (0x$NAL_TYPE)"
            ;;
    esac
else
    echo "    未找到NAL单元起始码"
fi

# 6. 测试FFmpeg参数
echo ""
echo "6. 测试FFmpeg参数..."

# 创建测试用的H.264文件
echo ""
echo "  测试1: 直接推流单个帧"
echo "  命令: ffmpeg -f h264 -i /tmp/test_frame.h264 -c:v copy -f flv -t 1 -y /tmp/test_output.flv"

# 尝试推流
if ffmpeg -f h264 -i /tmp/test_frame.h264 -c:v copy -f flv -t 1 -y /tmp/test_output.flv 2>/dev/null; then
    OUTPUT_SIZE=$(wc -c < /tmp/test_output.flv)
    echo "  ✅ 推流成功，输出文件大小: $OUTPUT_SIZE bytes"
else
    echo "  ❌ 推流失败"
fi

# 7. 测试连续推流
echo ""
echo "7. 测试连续推流..."

# 获取多条消息
echo "  获取多条消息进行连续推流测试..."
MESSAGES=$(redis-cli XREVRANGE "$STREAM_KEY" + - COUNT 5)

if [ -n "$MESSAGES" ]; then
    echo "  ✅ 获取到多条消息"
    
    # 创建连续H.264文件
    > /tmp/continuous.h264
    
    # 提取所有帧数据并合并
    echo "$MESSAGES" | grep -A 1 "frame_data" | grep -v "frame_data" | while read -r frame_data; do
        if [ -n "$frame_data" ]; then
            data_base64=$(echo "$frame_data" | jq -r '.data')
            echo "$data_base64" | base64 -d >> /tmp/continuous.h264
        fi
    done
    
    CONTINUOUS_SIZE=$(wc -c < /tmp/continuous.h264)
    echo "  连续H.264文件大小: $CONTINUOUS_SIZE bytes"
    
    # 测试连续推流
    echo "  测试连续推流..."
    if ffmpeg -f h264 -i /tmp/continuous.h264 -c:v copy -f flv -t 2 -y /tmp/continuous_output.flv 2>/dev/null; then
        CONTINUOUS_OUTPUT_SIZE=$(wc -c < /tmp/continuous_output.flv)
        echo "  ✅ 连续推流成功，输出文件大小: $CONTINUOUS_OUTPUT_SIZE bytes"
    else
        echo "  ❌ 连续推流失败"
    fi
else
    echo "  ❌ 无法获取多条消息"
fi

# 8. 清理临时文件
echo ""
echo "8. 清理临时文件..."
rm -f /tmp/test_frame.h264 /tmp/test_output.flv /tmp/continuous.h264 /tmp/continuous_output.flv
echo "✅ 清理完成"

echo ""
echo "=========================================="
echo "测试完成"
echo "=========================================="

# 总结
echo ""
echo "总结:"
echo "1. Redis数据格式: base64编码的H.264帧数据"
echo "2. 数据大小: $DATA_SIZE bytes"
echo "3. NAL单元数量: $NAL_COUNT 个长起始码"
echo "4. 需要验证FFmpeg参数是否正确处理这种格式"
