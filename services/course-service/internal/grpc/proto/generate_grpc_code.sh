#!/bin/bash

# 生成gRPC代码
protoc --go_out=. --go-grpc_out=. course.proto
protoc --go_out=. --go-grpc_out=. user_service.proto

# 将生成的代码移动到正确的目录
mkdir -p ../server/
cp github.com/edt-platform/service-edt-plat/services/course-service/internal/grpc/server/*.pb.go ../server/
rm -rf github.com/

# 给生成的代码添加包声明
sed -i '' 's/package server/package server/' ../server/*.pb.go

echo "gRPC code generation completed successfully!"