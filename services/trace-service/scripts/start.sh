#!/bin/bash

# Trace Service 启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo -e "${GREEN}🚀 启动 Trace Service...${NC}"
echo -e "${YELLOW}项目路径: ${PROJECT_ROOT}${NC}"

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go 未安装或不在 PATH 中${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Go 版本: $(go version)${NC}"

# 进入项目目录
cd "$PROJECT_ROOT"

# 检查配置文件
if [ ! -f "configs/config.yaml" ]; then
    echo -e "${RED}❌ 配置文件不存在: configs/config.yaml${NC}"
    exit 1
fi

echo -e "${GREEN}✅ 配置文件检查通过${NC}"

# 检查依赖
echo -e "${YELLOW}📦 检查 Go 依赖...${NC}"
if [ ! -d "vendor" ]; then
    echo -e "${YELLOW}⚠️  未发现 vendor 目录，正在下载依赖...${NC}"
    go mod download
    go mod tidy
else
    echo -e "${GREEN}✅ 依赖已就绪${NC}"
fi

# 构建服务
echo -e "${YELLOW}🔨 构建 Trace Service...${NC}"
go build -o bin/trace-service cmd/http/main.go

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ 构建成功${NC}"
else
    echo -e "${RED}❌ 构建失败${NC}"
    exit 1
fi

# 启动服务
echo -e "${GREEN}🚀 启动 Trace Service...${NC}"
echo -e "${YELLOW}服务将在 http://localhost:8097 启动${NC}"
echo -e "${YELLOW}按 Ctrl+C 停止服务${NC}"
echo ""

# 运行服务
./bin/trace-service
