#!/bin/bash

# 检查HLS文件是否在映射目录中生成
# 使用方法: ./check-hls-files.sh [stream_name]

# 默认流名称
STREAM_NAME=${1:-"test_stream_001"}

# 映射目录路径
HLS_DIR="$HOME/service-edt-plat/services/live-service/data/srs/html/live"
STREAM_DIR="$HLS_DIR/$STREAM_NAME"

echo "🔍 检查HLS文件生成状态..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📁 映射目录: $HLS_DIR"
echo "🎬 流名称: $STREAM_NAME"
echo "📂 流目录: $STREAM_DIR"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 检查映射目录是否存在
if [ ! -d "$HLS_DIR" ]; then
    echo "❌ 映射目录不存在: $HLS_DIR"
    echo "💡 请先启动SRS服务器: bash scripts/start-srs-custom.sh"
    exit 1
fi

echo "✅ 映射目录存在: $HLS_DIR"

# 检查流目录是否存在
if [ ! -d "$STREAM_DIR" ]; then
    echo "❌ 流目录不存在: $STREAM_DIR"
    echo "💡 请先开始推流到该流"
    echo ""
    echo "📡 推流地址: rtmp://localhost:1935/live/$STREAM_NAME"
    echo "🔗 播放地址: http://localhost:7080/live/$STREAM_NAME/index.m3u8"
    exit 1
fi

echo "✅ 流目录存在: $STREAM_DIR"

# 检查HLS文件
echo ""
echo "📁 检查HLS文件..."

# 检查index.m3u8文件
M3U8_FILE="$STREAM_DIR/index.m3u8"
if [ -f "$M3U8_FILE" ]; then
    echo "✅ 播放列表文件存在: index.m3u8"
    
    # 显示文件内容（前几行）
    echo "📄 播放列表内容预览:"
    head -5 "$M3U8_FILE" | sed 's/^/   /'
    
    # 检查.ts片段文件
    TS_FILES=$(find "$STREAM_DIR" -name "*.ts" | wc -l)
    if [ $TS_FILES -gt 0 ]; then
        echo "✅ 找到 $TS_FILES 个视频片段文件"
        
        # 显示最新的几个.ts文件
        echo "📹 最新的视频片段文件:"
        find "$STREAM_DIR" -name "*.ts" -type f -printf "%T@ %p\n" | sort -n | tail -3 | while read timestamp filepath; do
            filename=$(basename "$filepath")
            echo "   $filename"
        done
    else
        echo "❌ 未找到视频片段文件"
    fi
else
    echo "❌ 播放列表文件不存在: index.m3u8"
fi

# 显示目录内容
echo ""
echo "📂 流目录完整内容:"
ls -la "$STREAM_DIR" | sed 's/^/   /'

# 检查文件大小和修改时间
echo ""
echo "📊 文件统计信息:"
if [ -f "$M3U8_FILE" ]; then
    M3U8_SIZE=$(stat -f%z "$M3U8_FILE" 2>/dev/null || stat -c%s "$M3U8_FILE" 2>/dev/null || echo "unknown")
    M3U8_TIME=$(stat -f%m "$M3U8_FILE" 2>/dev/null || stat -c%Y "$M3U8_FILE" 2>/dev/null || echo "unknown")
    
    if [ "$M3U8_TIME" != "unknown" ]; then
        M3U8_TIME_READABLE=$(date -d "@$M3U8_TIME" 2>/dev/null || date -r "$M3U8_TIME" 2>/dev/null || echo "unknown")
        echo "   index.m3u8: ${M3U8_SIZE} bytes, 修改时间: $M3U8_TIME_READABLE"
    else
        echo "   index.m3u8: ${M3U8_SIZE} bytes"
    fi
fi

# 检查SRS服务器状态
echo ""
echo "🔍 检查SRS服务器状态..."
if curl -s http://localhost:1985/api/v1/versions > /dev/null 2>&1; then
    echo "✅ SRS服务器运行正常"
    
    # 获取流状态
    STREAM_STATUS=$(curl -s "http://localhost:1985/api/v1/streams" | grep -o "\"name\":\"$STREAM_NAME\"" 2>/dev/null || echo "")
    if [ -n "$STREAM_STATUS" ]; then
        echo "✅ 流 $STREAM_NAME 正在SRS中运行"
    else
        echo "❌ 流 $STREAM_NAME 未在SRS中运行"
    fi
else
    echo "❌ SRS服务器未运行或无法访问"
fi

echo ""
echo "🎯 推流测试完成！"
echo "💡 如果看到HLS文件，说明推流到OSSRS服务器成功！"
