#!/bin/bash

# 详细输出测试脚本
# 用于展示所有测试的详细输出信息

echo "🚀 开始运行详细输出测试..."
echo "============================================================"

# 设置颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 测试1: NAL start code处理功能测试
echo -e "${BLUE}📋 测试1: NAL start code处理功能测试${NC}"
echo "============================================================"
go test -v ./internal/streamer -run TestVideoStreaming/TestNALStartCodeProcessing -timeout 30s
echo ""

# 测试2: 视频数据解析测试
echo -e "${BLUE}📋 测试2: 视频数据解析测试${NC}"
echo "============================================================"
go test -v ./internal/streamer -run TestVideoStreaming/ParseVideoData -timeout 30s
echo ""

# 测试3: FFmpeg推流测试
echo -e "${BLUE}📋 测试3: FFmpeg推流测试${NC}"
echo "============================================================"
go test -v ./internal/streamer -run TestVideoStreaming/TestFFmpegStreamingToOSSRS -timeout 30s
echo ""

# 测试4: 视频格式验证测试
echo -e "${BLUE}📋 测试4: 视频格式验证测试${NC}"
echo "============================================================"
go test -v ./internal/streamer -run TestVideoStreaming/TestValidateVideoFormat -timeout 30s
echo ""

# 测试5: 完整测试套件
echo -e "${BLUE}📋 测试5: 完整测试套件${NC}"
echo "============================================================"
go test -v ./internal/streamer -run TestVideoStreaming -timeout 60s
echo ""

echo -e "${GREEN}✅ 所有测试完成！${NC}"
echo "============================================================"
