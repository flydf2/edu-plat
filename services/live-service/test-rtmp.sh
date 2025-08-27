#!/bin/bash

# WebSocket推流测试脚本

echo "🚀 开始测试WebSocket推流到RTMP功能..."

# 检查必要的工具是否安装
if ! command -v ffmpeg &> /dev/null; then
    echo "❌ FFmpeg未安装，请先安装FFmpeg"
    exit 1
fi

if ! command -v curl &> /dev/null; then
    echo "❌ curl未安装"
    exit 1
fi

# 检查SRS服务器是否运行
echo "🔍 检查SRS服务器..."
if ! curl -s http://localhost:1985/api/v1/summaries &> /dev/null; then
    echo "❌ SRS服务器未运行，请先启动SRS服务器"
    exit 1
fi

echo "✅ SRS服务器运行正常"

# 检查直播服务是否运行
echo "🔍 检查直播服务..."
if ! curl -s http://localhost:8098/api/v1/health &> /dev/null; then
    echo "❌ 直播服务未运行，请先启动直播服务"
    exit 1
fi

echo "✅ 直播服务运行正常"

# 使用测试token获取用户房间列表
echo "🎬 获取用户房间列表..."
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NTYzNTMzNDAsInVzZXJfaWQiOjEsInVzZXJfdHlwZSI6InRlc3QiLCJ1c2VybmFtZSI6InRlc3R1c2VyIn0.KN51eP7EhSFeTQ0lZqg74Ag-xuCILCyzF_Hc-LezLVs"
ROOMS_RESPONSE=$(curl -s -X GET http://localhost:8098/api/v1/live/rooms/my \
    -H "Authorization: Bearer $TOKEN")

echo "房间列表响应: $ROOMS_RESPONSE"

# 提取第一个房间的ID和推流密钥
ROOM_ID=$(echo $ROOMS_RESPONSE | grep -o '"room_id":"[^"]*' | head -1 | cut -d'"' -f4)
STREAM_KEY=$(echo $ROOMS_RESPONSE | grep -o '"stream_key":"[^"]*' | head -1 | cut -d'"' -f4)

if [ -z "$ROOM_ID" ] || [ -z "$STREAM_KEY" ]; then
    echo "❌ 无法提取房间ID或推流密钥"
    echo "💡 提示：您可能需要手动创建一个测试房间，或者确保直播服务正常运行"
    exit 1
fi

echo "📋 房间信息:"
echo "   房间ID: $ROOM_ID"
echo "   推流密钥: $STREAM_KEY"

# 显示推流和播放地址
echo "🔗 推流和播放地址:"
echo "   WebSocket推流地址: ws://localhost:8098/api/v1/live/ws/publish/$STREAM_KEY"
echo "   RTMP播放地址: rtmp://localhost:1935/live/$STREAM_KEY"
echo "   HLS播放地址: http://localhost:7080/live/$STREAM_KEY.m3u8"

echo ""
echo "🎉 测试环境准备完成！"
echo ""
echo "💡 下一步操作建议:"
echo "   1. 使用FFmpeg推流到WebSocket地址进行测试"
echo "   2. 使用播放器播放RTMP或HLS地址验证推流效果"
echo ""
echo "📺 示例FFmpeg推流命令:"
echo "   ffmpeg -re -i input.mp4 -c copy -f flv rtmp://localhost:1935/live/$STREAM_KEY"
echo ""
echo "🌐 示例HLS播放地址:"
echo "   http://localhost:7080/live/$STREAM_KEY.m3u8"