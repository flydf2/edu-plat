#!/bin/bash

# 进入项目目录
cd $(dirname $0)

# 整理依赖并安装缺失的包
echo "正在整理依赖并安装缺失的包..."
go mod tidy

# 生成gRPC代码
echo "正在生成gRPC代码..."
cd internal/grpc/proto
bash generate_grpc_code.sh

# 返回项目根目录
cd ../../../..

# 编译gRPC服务器
echo "正在编译gRPC服务器..."
go build -o bin/grpc-server cmd/grpc-server/main.go

# 启动gRPC服务器
echo "启动gRPC服务器..."
./bin/grpc-server

# 输出成功信息
echo "gRPC服务启动成功!"