#!/bin/bash

# 生成gRPC代码
protoc --go_out=. --go-grpc_out=. course.proto

# 将生成的代码移动到正确的目录
mv *.pb.go ../server/

# 给生成的代码添加包声明
sed -i '' 's/package proto/package server/' ../server/*.pb.go

echo "gRPC code generation completed successfully!"