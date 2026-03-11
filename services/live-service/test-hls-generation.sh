#!/bin/bash

# HLS文件生成测试脚本

echo "🎬 开始生成HLS文件测试..."

# 检查SRS是否运行
if ! docker ps | grep -q "srs-server"; then
    echo "❌ SRS服务器未运行，请先启动SRS"
    exit 1
fi

# 检查是否有测试视频文件
TEST_VIDEO="/System/Volumes/Data/webcode/service-edt-plat/services/live-service/data/demo.flv"
if [ ! -f "$TEST_VIDEO" ]; then
    echo "❌ 测试视频文件不存在: $TEST_VIDEO"
    exit 1
fi

echo "📹 使用测试视频文件: $TEST_VIDEO"

# 推流到SRS生成HLS
echo "🚀 开始推流到SRS..."
STREAM_NAME="test_record_stream_5"
RTMP_URL="rtmp://localhost:1935/live/$STREAM_NAME"

# 使用ffmpeg推流，生成HLS
ffmpeg -re -i "$TEST_VIDEO" \
    -c:v libx264 -preset fast -crf 23 \
    -c:a aac -b:a 128k \
    -f flv "$RTMP_URL" &

FFMPEG_PID=$!

echo "⏳ 推流进行中... (PID: $FFMPEG_PID)"
echo "📺 HLS播放地址: http://localhost:9000/live/live/$STREAM_NAME.m3u8"

# 等待一段时间让HLS文件生成
sleep 10

# 检查HLS文件是否生成
echo "🔍 检查HLS文件生成状态..."
docker exec srs-server ls -la /usr/local/srs/objs/nginx/html/live/live/ 2>/dev/null

# 测试HLS播放地址
echo "🌐 测试HLS播放地址..."
curl -I "http://localhost:9000/live/live/$STREAM_NAME.m3u8"

echo ""
echo "📋 使用说明："
echo "1. 打开 hls-player.html 页面"
echo "2. 输入播放地址: http://localhost:9000/live/live/$STREAM_NAME.m3u8"
echo "3. 点击播放按钮"
echo ""
echo "🛑 停止推流: kill $FFMPEG_PID"
echo "🛑 或者按 Ctrl+C 停止此脚本"

# 等待用户中断
trap "echo '🛑 停止推流...'; kill $FFMPEG_PID 2>/dev/null; exit 0" INT
wait $FFMPEG_PID
