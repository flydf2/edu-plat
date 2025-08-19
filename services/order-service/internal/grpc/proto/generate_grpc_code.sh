#!/bin/bash

# 生成gRPC代码，指定模块路径
protoc --go_out=. --go_opt=module=github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc/server --go-grpc_out=. --go-grpc_opt=module=github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc/server order.proto

# 创建server目录（如果不存在）
mkdir -p ../server/

# 将生成的代码移动到正确的目录
cp github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc/server/*.pb.go ../server/
rm -rf github.com/

# 确保生成的代码有正确的包声明
sed -i '' 's/package server/package server/' ../server/*.pb.go

echo "gRPC code generation completed successfully!"