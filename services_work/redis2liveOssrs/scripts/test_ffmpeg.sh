#!/bin/bash

# FFmpeg推流功能测试脚本
# 用于测试Go代码的FFmpeg推流功能

set -e

echo "=========================================="
echo "FFmpeg推流功能测试"
echo "=========================================="

# 检查依赖
echo "检查依赖..."

# 检查FFmpeg
if ! command -v ffmpeg &> /dev/null; then
    echo "错误: FFmpeg未安装"
    echo "请安装FFmpeg: brew install ffmpeg (macOS) 或 sudo apt-get install ffmpeg (Ubuntu)"
    exit 1
fi

# 检查curl
if ! command -v curl &> /dev/null; then
    echo "错误: curl未安装"
    exit 1
fi

echo "✓ FFmpeg已安装"
echo "✓ curl已安装"

# 检查OSSRS服务
echo ""
echo "检查OSSRS服务..."
if curl -s http://localhost:1985/api/v1/summaries > /dev/null; then
    echo "✓ OSSRS服务运行正常"
else
    echo "⚠️  OSSRS服务不可用，测试将被跳过"
    echo "请确保OSSRS服务运行在 http://localhost:1985"
fi

# 检查demo.flv文件
echo ""
echo "检查测试文件..."
if [ -f "demo.flv" ]; then
    echo "✓ demo.flv文件存在"
    file_size=$(ls -lh demo.flv | awk '{print $5}')
    echo "  文件大小: $file_size"
else
    echo "⚠️  demo.flv文件不存在，相关测试将被跳过"
fi

# 运行测试
echo ""
echo "运行单元测试..."
echo "=========================================="

# 设置测试环境变量
export GO_ENV=test

# 运行FFmpeg推流测试
echo "测试1: demo.flv文件推流测试"
go test -v -run TestFFmpegStreamerWithDemoFLV ./internal/streamer/

echo ""
echo "测试2: 生成H.264视频流推流测试"
go test -v -run TestFFmpegStreamerWithGeneratedH264 ./internal/streamer/

echo ""
echo "性能测试: FFmpeg推流性能测试"
go test -v -run BenchmarkFFmpegStreamer -bench=. ./internal/streamer/

echo ""
echo "=========================================="
echo "测试完成"
echo "=========================================="

# 显示录制文件信息
echo ""
echo "检查录制文件..."
record_dir="./objs/nginx/html/record"
if [ -d "$record_dir" ]; then
    echo "录制目录: $record_dir"
    if [ "$(ls -A $record_dir 2>/dev/null)" ]; then
        echo "录制文件:"
        find $record_dir -name "*.flv" -type f -exec ls -lh {} \; | head -10
    else
        echo "录制目录为空"
    fi
else
    echo "录制目录不存在: $record_dir"
fi

echo ""
echo "测试说明:"
echo "1. 如果测试失败，请检查OSSRS服务是否正常运行"
echo "2. 录制文件保存在 ./objs/nginx/html/record/ 目录下"
echo "3. 可以通过 http://localhost:9000/record/ 访问录制文件"
echo "4. 推流地址格式: rtmp://localhost:1935/live/{room_id}"
