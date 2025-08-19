#!/bin/bash

# 生成gRPC代码的脚本

# 确保脚本在错误发生时退出
set -e

# 定义颜色变量
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # 无颜色

# 检查protoc是否安装
if ! command -v protoc &> /dev/null
then
    echo -e "${RED}错误: protoc 未安装。请先安装Protocol Buffers编译器。${NC}"
    echo -e "${BLUE}安装指南: https://grpc.io/docs/protoc-installation/${NC}"
    exit 1
fi

# 检查protoc-gen-go和protoc-gen-go-grpc是否安装
if ! command -v protoc-gen-go &> /dev/null
then
    echo -e "${YELLOW}警告: protoc-gen-go 未安装。正在尝试安装...${NC}"
    go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28
fi

if ! command -v protoc-gen-go-grpc &> /dev/null
then
    echo -e "${YELLOW}警告: protoc-gen-go-grpc 未安装。正在尝试安装...${NC}"
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2
fi

# 定义proto文件路径
PROTO_FILE="/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/grpc/user_service.proto"

# 检查proto文件是否存在
if [ ! -f "$PROTO_FILE" ]
then
    echo -e "${RED}错误: 找不到proto文件: $PROTO_FILE${NC}"
    exit 1
fi

# 创建输出目录（如果不存在）
OUTPUT_DIR="/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/grpc"
mkdir -p "$OUTPUT_DIR"

# 生成Go代码
echo -e "${BLUE}正在生成gRPC代码...${NC}"
protoc --proto_path=/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/grpc --go_out=$OUTPUT_DIR --go-grpc_out=$OUTPUT_DIR $PROTO_FILE

# 检查生成是否成功
if [ $? -eq 0 ]
then
    echo -e "${GREEN}成功生成gRPC代码!${NC}"
    echo -e "${BLUE}生成的文件:${NC}"
    ls -la $OUTPUT_DIR/*pb.go
else
    echo -e "${RED}生成gRPC代码失败!${NC}"
    exit 1
fi

# 更新go.mod
echo -e "${BLUE}正在更新go.mod...${NC}"
go mod tidy

echo -e "${GREEN}完成!${NC}"