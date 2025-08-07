#!/bin/bash

# 验证通过教师ID获取教师信息功能

# 基础路径
base_path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service"

# 必需文件列表
required_files=("$base_path/internal/service/teacher_service.go" "$base_path/internal/repository/teacher_repository.go" "$base_path/internal/handler/teacher_handler.go" "$base_path/internal/router/router.go")

# 检查必需文件是否存在
for file in "${required_files[@]}"; do
    if [ ! -f "$file" ]; then
        echo "错误: 文件 $file 不存在"
        exit 1
    fi
done

# 检查关键功能实现
check_content() {
    file=$1
    search_term=$2
    if grep -q "$search_term" "$file"; then
        echo "✓ 文件 $file 包含 '$search_term'"
    else
        echo "错误: 文件 $file 不包含 '$search_term'"
        exit 1
    fi
}

# 检查服务层实现
check_content "$base_path/internal/service/teacher_service.go" "GetTeacherByID"
check_content "$base_path/internal/service/teacher_service.go" "s.teacherRepo.GetByID"

# 检查仓库层实现
check_content "$base_path/internal/repository/teacher_repository.go" "GetByID"
check_content "$base_path/internal/repository/teacher_repository.go" "First(&profile, id)"

# 检查处理器实现
check_content "$base_path/internal/handler/teacher_handler.go" "GetTeacherByID"
check_content "$base_path/internal/handler/teacher_handler.go" "h.teacherService.GetTeacherByID"

# 检查路由配置
check_content "$base_path/internal/router/router.go" "auth.GET(\"/teachers/:id\", teacherHandler.GetTeacherByID)"

# 验证成功
cat << EOF

通过教师ID获取教师信息功能验证成功
已实现的功能：
1. 在TeacherService接口中添加了GetTeacherByID方法
2. 在teacherRepository接口中添加了GetByID方法并实现
3. 在TeacherHandler中添加了GetTeacherByID方法
4. 在路由配置中添加了新的路由 GET /teachers/:id

下一步建议：
1. 运行单元测试和集成测试来验证功能正确性
2. 确保前端集成了这个新API
EOF

exit 0