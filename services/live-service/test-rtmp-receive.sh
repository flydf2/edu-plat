#!/bin/bash

# RTMP推流接收测试脚本
# 用于验证推流是否成功到达RTMP服务器

echo "🧪 RTMP推流接收测试"
echo "=================="

# 检查FFmpeg是否安装
if ! command -v ffmpeg &> /dev/null; then
    echo "❌ FFmpeg未安装，请先安装FFmpeg"
    exit 1
fi

# 配置参数
STREAM_KEY="test_stream_001"
RTMP_URL="rtmp://localhost:1935/live/$STREAM_KEY"
OUTPUT_FILE="received_stream_$(date +%Y%m%d_%H%M%S).flv"
DURATION=10

echo "📡 推流地址: $RTMP_URL"
echo "📁 输出文件: $OUTPUT_FILE"
echo "⏱️  接收时长: $DURATION 秒"
echo ""

echo "🎬 开始接收RTMP流..."
echo "📹 请确保推流端正在运行"
echo ""

# 使用FFmpeg接收RTMP流
ffmpeg -i "$RTMP_URL" \
    -t "$DURATION" \
    -c copy \
    -f flv \
    "$OUTPUT_FILE" \
    -y

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ 推流接收成功！"
    echo "📁 文件已保存: $OUTPUT_FILE"
    
    # 显示文件信息
    if [ -f "$OUTPUT_FILE" ]; then
        echo ""
        echo "📊 文件信息:"
        ls -lh "$OUTPUT_FILE"
        
        # 获取视频信息
        echo ""
        echo "🎬 视频信息:"
        ffprobe -v quiet -print_format json -show_format -show_streams "$OUTPUT_FILE" 2>/dev/null | \
        jq -r '.streams[] | select(.codec_type=="video") | "分辨率: \(.width)x\(.height), 码率: \(.bit_rate)bps, 帧率: \(.r_frame_rate)"' 2>/dev/null || \
        echo "无法获取详细视频信息"
    fi
else
    echo ""
    echo "❌ 推流接收失败"
    echo "可能的原因："
    echo "1. 推流端未启动"
    echo "2. RTMP服务器未运行"
    echo "3. 网络连接问题"
    echo "4. 流密钥不匹配"
fi

echo ""
echo "🔍 调试建议："
echo "1. 检查推流端是否正在运行"
echo "2. 确认RTMP服务器状态"
echo "3. 验证流密钥是否正确"
echo "4. 检查网络连接"
