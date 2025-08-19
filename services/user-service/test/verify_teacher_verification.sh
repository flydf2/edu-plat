#!/bin/bash

# 验证教师认证状态更新功能

# 设置基础路径
base_path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service"

# 检查文件是否存在
required_files=("$base_path/internal/service/teacher_service.go" \
                "$base_path/internal/handler/teacher_handler.go" \
                "$base_path/internal/dto/request/teacher_request.go" \
                "$base_path/internal/router/router.go")

# 检查必需文件是否存在
for file in "${required_files[@]}"; do
    if [ ! -f "$file" ]; then
        echo "错误: 文件 $file 不存在"
        exit 1
    fi
done

echo "所有必需文件已存在"

# 检查代码中是否包含关键函数和路由
check_content() {
    file=$1
    search_str=$2
    if ! grep -q "$search_str" "$file"; then
        echo "错误: 在文件 $file 中未找到 '$search_str'"
        exit 1
    fi
}

# 检查教师服务中的方法
check_content "$base_path/internal/service/teacher_service.go" "UpdateTeacherVerificationStatus"

# 检查教师处理器中的方法
check_content "$base_path/internal/handler/teacher_handler.go" "UpdateTeacherVerificationStatus"

# 检查请求DTO定义
check_content "$base_path/internal/dto/request/teacher_request.go" "UpdateTeacherVerificationStatusRequest"

# 检查路由配置
check_content "$base_path/internal/router/router.go" "/teachers/:id/verification"

# 显示验证成功信息
echo "教师认证状态更新功能验证成功"

echo "下一步建议: 运行单元测试和集成测试来验证功能正确性"

exit 0