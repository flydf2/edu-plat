#!/bin/bash

# Redis2LiveOssrs 启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo -e "${GREEN}Redis2LiveOssrs 服务启动脚本${NC}"
echo "=================================="

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo -e "${RED}错误: Go 未安装或不在PATH中${NC}"
    exit 1
fi

echo -e "${GREEN}Go 版本:${NC} $(go version)"

# 检查FFmpeg
if ! command -v ffmpeg &> /dev/null; then
    echo -e "${YELLOW}警告: FFmpeg 未安装，推流功能可能无法正常工作${NC}"
    echo "请安装FFmpeg: brew install ffmpeg (macOS) 或 apt-get install ffmpeg (Ubuntu)"
fi

# 检查Redis
if ! command -v redis-cli &> /dev/null; then
    echo -e "${YELLOW}警告: Redis 未安装或未在PATH中${NC}"
    echo "请确保Redis服务正在运行"
fi

# 检查配置文件
if [ ! -f "configs/config.yaml" ]; then
    echo -e "${RED}错误: 配置文件 configs/config.yaml 不存在${NC}"
    exit 1
fi

echo -e "${GREEN}配置文件检查通过${NC}"

# 创建日志目录
mkdir -p logs

# 下载依赖
echo -e "${GREEN}下载Go依赖...${NC}"
go mod tidy

# 构建项目
echo -e "${GREEN}构建项目...${NC}"
go build -o bin/redis2liveOssrs cmd/main.go

if [ $? -eq 0 ]; then
    echo -e "${GREEN}构建成功${NC}"
else
    echo -e "${RED}构建失败${NC}"
    exit 1
fi

# 检查端口是否被占用
PORT=$(grep -E '^\s*port:' configs/config.yaml | awk '{print $2}')
if [ -n "$PORT" ]; then
    if lsof -Pi :$PORT -sTCP:LISTEN -t >/dev/null 2>&1; then
        echo -e "${YELLOW}警告: 端口 $PORT 已被占用${NC}"
        echo "请检查是否有其他服务在使用此端口，或修改配置文件中的端口设置"
    fi
fi

# 启动服务
echo -e "${GREEN}启动Redis2LiveOssrs服务...${NC}"
echo "服务将在后台运行，日志输出到 logs/redis2liveOssrs.log"
echo "API服务地址: http://localhost:$PORT"
echo ""
echo "按 Ctrl+C 停止服务"
echo ""

# 启动服务
./bin/redis2liveOssrs
