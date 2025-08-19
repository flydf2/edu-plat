#!/bin/bash

# 修复依赖问题的脚本

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # 无颜色

# 检查并安装Gin依赖
install_gin() {
    echo -e "${BLUE}检查并安装Gin依赖...${NC}"
    if grep -q "github.com/gin-gonic/gin" go.mod; then
        echo -e "${YELLOW}Gin依赖已存在，更新依赖...${NC}"
        go get -u github.com/gin-gonic/gin
    else
        echo -e "${GREEN}添加Gin依赖...${NC}"
        go get github.com/gin-gonic/gin
    fi
}

# 运行go mod tidy
run_mod_tidy() {
    echo -e "${BLUE}运行go mod tidy整理依赖...${NC}"
    go mod tidy
    if [ $? -ne 0 ]; then
        echo -e "${RED}go mod tidy失败${NC}"
        exit 1
    fi
    echo -e "${GREEN}依赖整理完成${NC}"
}

# 修复student_handler.go中的导入问题
fix_student_handler() {
    echo -e "${BLUE}修复student_handler.go中的导入问题...${NC}"
    # 检查是否存在导入路径问题，如果是相对路径则改为绝对路径
    sed -i '' 's#github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request#./internal/dto/request#g' internal/handler/student_handler.go
    sed -i '' 's#github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/response#./internal/dto/response#g' internal/handler/student_handler.go
    sed -i '' 's#github.com/edt-platform/service-edt-plat/services/user-service/internal/service#./internal/service#g' internal/handler/student_handler.go
    echo -e "${GREEN}student_handler.go导入问题修复完成${NC}"
}

# 运行所有修复
run_fixes() {
    install_gin
    run_mod_tidy
    fix_student_handler
    echo -e "\n${GREEN}所有依赖问题修复完成！${NC}"
    echo -e "${YELLOW}建议运行 go build 来验证修复是否成功${NC}"
}

# 执行修复
run_fixes