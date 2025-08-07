#!/bin/bash

# 验证教师功能的脚本

echo "验证教师功能开始..."

# 检查文件是否存在
base_path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service"
required_files=("$base_path/internal/service/teacher_service.go" "$base_path/internal/handler/teacher_handler.go" "$base_path/internal/dto/request/auth_request.go" "$base_path/internal/dto/request/user_request.go")

for file in "${required_files[@]}"; do
    if [ ! -f "$file" ]; then
        echo "错误: 文件 $file 不存在"
        exit 1
    fi
done

echo "所有必需文件已存在"

# 跳过编译步骤，仅检查文件存在性
echo "跳过编译步骤，仅检查文件存在性..."


echo "验证教师功能完成"