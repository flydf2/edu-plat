#!/bin/bash

# 视频推流单元测试运行脚本
# 用于测试video.json数据解析、FFmpeg推流、格式验证和FLV转换功能

set -e

echo "=========================================="
echo "视频推流单元测试"
echo "=========================================="

# 检查必要的工具
echo "检查必要的工具..."

# 检查FFmpeg
if ! command -v ffmpeg &> /dev/null; then
    echo "错误: FFmpeg未安装，请先安装FFmpeg"
    echo "安装命令: brew install ffmpeg (macOS) 或 apt-get install ffmpeg (Ubuntu)"
    exit 1
fi

# 检查FFprobe
if ! command -v ffprobe &> /dev/null; then
    echo "错误: FFprobe未安装，请先安装FFmpeg（包含FFprobe）"
    exit 1
fi

echo "✓ FFmpeg和FFprobe已安装"

# 检查测试数据文件
echo "检查测试数据文件..."

if [ ! -f "video.json" ]; then
    echo "错误: video.json文件不存在"
    exit 1
fi

if [ ! -f "video.format.json" ]; then
    echo "错误: video.format.json文件不存在"
    exit 1
fi

echo "✓ 测试数据文件存在"

# 创建输出目录
echo "创建测试输出目录..."
mkdir -p test_output
echo "✓ 测试输出目录已创建"

# 运行单元测试
echo "运行单元测试..."
echo "=========================================="

# 运行所有测试
go test -v ./internal/streamer -run TestVideoStreaming

echo "=========================================="

# 运行性能测试
echo "运行性能测试..."
go test -bench=BenchmarkVideoStreaming -benchmem ./internal/streamer

echo "=========================================="

# 检查测试输出文件
echo "检查测试输出文件..."
if [ -d "test_output" ]; then
    echo "测试输出文件:"
    ls -la test_output/
    
    # 检查FLV文件
    if [ -f "test_output/test_video.flv" ]; then
        echo "✓ FLV文件已生成"
        
        # 显示文件信息
        echo "FLV文件信息:"
        ffprobe -v quiet -print_format json -show_format -show_streams test_output/test_video.flv | jq .
    else
        echo "⚠ FLV文件未生成"
    fi
else
    echo "⚠ 测试输出目录不存在"
fi

echo "=========================================="
echo "测试完成！"
echo "=========================================="

# 清理提示
echo "注意: 测试完成后，可以手动清理测试输出文件:"
echo "rm -rf test_output/"
