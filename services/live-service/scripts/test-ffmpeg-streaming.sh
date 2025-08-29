#!/bin/bash

# FFmpeg推流功能测试脚本

set -e

echo "=== FFmpeg推流功能测试 ==="

# 检查FFmpeg是否安装
if ! command -v ffmpeg &> /dev/null; then
    echo "❌ FFmpeg未安装，请先安装FFmpeg"
    echo "Ubuntu/Debian: sudo apt install ffmpeg"
    echo "CentOS/RHEL: sudo yum install ffmpeg"
    echo "macOS: brew install ffmpeg"
    exit 1
fi

echo "✅ FFmpeg已安装"

# 获取FFmpeg版本
FFMPEG_VERSION=$(ffmpeg -version | head -n1)
echo "📺 FFmpeg版本: $FFMPEG_VERSION"

# 检查是否支持常用编码器
echo "🔍 检查编码器支持..."

# 检查H.264编码器
if ffmpeg -hide_banner -encoders 2>/dev/null | grep -q "libx264"; then
    echo "✅ H.264编码器 (libx264) 支持"
else
    echo "❌ H.264编码器 (libx264) 不支持"
fi

# 检查AAC编码器
if ffmpeg -hide_banner -encoders 2>/dev/null | grep -q "aac"; then
    echo "✅ AAC编码器支持"
else
    echo "❌ AAC编码器不支持"
fi

# 检查NVIDIA GPU编码器
if ffmpeg -hide_banner -encoders 2>/dev/null | grep -q "h264_nvenc"; then
    echo "✅ NVIDIA GPU编码器 (h264_nvenc) 支持"
else
    echo "⚠️  NVIDIA GPU编码器 (h264_nvenc) 不支持"
fi

# 测试生成测试视频
echo "🎬 测试生成测试视频..."
TEST_VIDEO="/tmp/test_video.mp4"

if [ ! -f "$TEST_VIDEO" ]; then
    echo "生成测试视频文件..."
    ffmpeg -y -f lavfi -i "testsrc=duration=10:size=1280x720:rate=30" \
           -f lavfi -i "sine=frequency=1000:duration=10" \
           -c:v libx264 -preset ultrafast -tune zerolatency \
           -c:a aac -b:a 128k \
           "$TEST_VIDEO" >/dev/null 2>&1
    
    if [ -f "$TEST_VIDEO" ]; then
        echo "✅ 测试视频生成成功: $TEST_VIDEO"
    else
        echo "❌ 测试视频生成失败"
        exit 1
    fi
else
    echo "✅ 测试视频已存在: $TEST_VIDEO"
fi

# 检查RTMP服务器端口
echo "🌐 检查RTMP服务器端口..."
RTMP_PORT=1935

if netstat -an 2>/dev/null | grep -q ":$RTMP_PORT " || ss -an 2>/dev/null | grep -q ":$RTMP_PORT "; then
    echo "✅ RTMP端口 $RTMP_PORT 可用"
else
    echo "⚠️  RTMP端口 $RTMP_PORT 不可用，可能需要启动SRS服务器"
fi

# 测试FFmpeg命令构建
echo "🔧 测试FFmpeg命令构建..."

# 测试源推流命令
echo "测试源推流命令:"
TESTSRC_CMD="ffmpeg -f lavfi -i 'testsrc=duration=5:size=1280x720:rate=30' \
           -f lavfi -i 'sine=frequency=1000:duration=5' \
           -c:v libx264 -preset ultrafast -tune zerolatency \
           -c:a aac -b:a 128k \
           -f flv rtmp://localhost:1935/live/test_stream"

echo "$TESTSRC_CMD"

# 文件推流命令
echo "文件推流命令:"
FILE_CMD="ffmpeg -i '$TEST_VIDEO' \
        -c:v libx264 -preset fast -tune zerolatency \
        -c:a aac -b:a 128k \
        -f flv rtmp://localhost:1935/live/file_stream"

echo "$FILE_CMD"

# 性能测试
echo "📊 性能测试..."

# 测试编码性能
echo "测试H.264编码性能..."
time ffmpeg -y -f lavfi -i "testsrc=duration=5:size=1280x720:rate=30" \
           -c:v libx264 -preset ultrafast -tune zerolatency \
           -f null - >/dev/null 2>&1

echo "测试H.264编码性能（fast预设）..."
time ffmpeg -y -f lavfi -i "testsrc=duration=5:size=1280x720:rate=30" \
           -c:v libx264 -preset fast -tune zerolatency \
           -f null - >/dev/null 2>&1

# 清理测试文件
echo "🧹 清理测试文件..."
if [ -f "$TEST_VIDEO" ]; then
    rm -f "$TEST_VIDEO"
    echo "✅ 测试视频已清理"
fi

echo ""
echo "=== 测试完成 ==="
echo ""
echo "📝 下一步操作建议:"
echo "1. 启动SRS服务器: ./scripts/start-srs.sh"
echo "2. 运行Go测试: go test ./internal/service/streaming/..."
echo "3. 启动直播服务: go run cmd/http/main.go"
echo ""
echo "🎯 支持的推流类型:"
echo "- 测试源推流 (testsrc): 生成测试视频和音频"
echo "- 文件推流 (file): 从视频文件推流"
echo "- RTMP流推流 (rtmp): 从其他RTMP源推流"
echo ""
echo "🔧 常用配置参数:"
echo "- 视频编码器: libx264, h264_nvenc, libx265"
echo "- 音频编码器: aac, mp3, opus"
echo "- 编码预设: ultrafast, fast, medium, slow"
echo "- 调优选项: zerolatency, film, animation"
