#!/bin/bash

# 验证学生列表API功能的测试脚本

# 变量定义
base_url="http://localhost:8080"
login_endpoint="${base_url}/users/login"
student_list_endpoint="${base_url}/students"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # 无颜色

# 登录获取token
login() {
    echo -e "${BLUE}正在登录获取token...${NC}"
    response=$(curl -s -X POST ${login_endpoint} -H "Content-Type: application/json" -d '{"username":"admin","password":"123456"}')
    token=$(echo $response | jq -r '.data.token')
    if [ "$token" = "null" ] || [ -z "$token" ]; then
        echo -e "${RED}登录失败: ${response}${NC}"
        exit 1
    fi
    echo -e "${GREEN}登录成功，token获取完毕${NC}"
}

# 测试学生列表API - 无参数
 test_student_list_no_params() {
    echo -e "\n${BLUE}测试1: 无参数获取学生列表${NC}"
    response=$(curl -s -X GET ${student_list_endpoint} -H "Authorization: Bearer ${token}")
    status_code=$(echo $response | jq -r '.code')
    if [ "$status_code" -ne 200 ]; then
        echo -e "${RED}测试失败: 期望状态码200，实际为${status_code}${NC}"
        echo "响应内容: ${response}"
        return 1
    fi
    total=$(echo $response | jq -r '.data.total')
    list_length=$(echo $response | jq -r '.data.list | length')
    echo -e "${GREEN}测试成功: 获取到${total}个学生，当前返回${list_length}个${NC}"
    echo "响应内容: ${response}"
    return 0
}

# 测试学生列表API - 分页参数
 test_student_list_pagination() {
    echo -e "\n${BLUE}测试2: 使用分页参数获取学生列表${NC}"
    response=$(curl -s -X GET "${student_list_endpoint}?page=1&page_size=5" -H "Authorization: Bearer ${token}")
    status_code=$(echo $response | jq -r '.code')
    if [ "$status_code" -ne 200 ]; then
        echo -e "${RED}测试失败: 期望状态码200，实际为${status_code}${NC}"
        echo "响应内容: ${response}"
        return 1
    fi
    list_length=$(echo $response | jq -r '.data.list | length')
    if [ "$list_length" -ne 5 ] && [ "$list_length" -ne $(echo $response | jq -r '.data.total') ]; then
        echo -e "${RED}测试失败: 期望返回5个学生，实际返回${list_length}个${NC}"
        echo "响应内容: ${response}"
        return 1
    fi
    echo -e "${GREEN}测试成功: 分页获取学生列表正常${NC}"
    echo "响应内容: ${response}"
    return 0
}

# 测试学生列表API - 筛选参数
 test_student_list_filter() {
    echo -e "\n${BLUE}测试3: 使用筛选参数获取学生列表${NC}"
    response=$(curl -s -X GET "${student_list_endpoint}?grade=高一" -H "Authorization: Bearer ${token}")
    status_code=$(echo $response | jq -r '.code')
    if [ "$status_code" -ne 200 ]; then
        echo -e "${RED}测试失败: 期望状态码200，实际为${status_code}${NC}"
        echo "响应内容: ${response}"
        return 1
    fi
    total=$(echo $response | jq -r '.data.total')
    echo -e "${GREEN}测试成功: 获取到${total}个高一学生${NC}"
    echo "响应内容: ${response}"
    return 0
}

# 测试学生列表API - 多条件组合
 test_student_list_combination() {
    echo -e "\n${BLUE}测试4: 多条件组合筛选学生列表${NC}"
    response=$(curl -s -X GET "${student_list_endpoint}?grade=高一&subject=数学&page=1&page_size=5" -H "Authorization: Bearer ${token}")
    status_code=$(echo $response | jq -r '.code')
    if [ "$status_code" -ne 200 ]; then
        echo -e "${RED}测试失败: 期望状态码200，实际为${status_code}${NC}"
        echo "响应内容: ${response}"
        return 1
    fi
    total=$(echo $response | jq -r '.data.total')
    list_length=$(echo $response | jq -r '.data.list | length')
    echo -e "${GREEN}测试成功: 获取到${total}个高一数学学生，当前返回${list_length}个${NC}"
    echo "响应内容: ${response}"
    return 0
}

# 运行测试
run_tests() {
    login
    if ! test_student_list_no_params; then
        exit 1
    fi
    if ! test_student_list_pagination; then
        exit 1
    fi
    if ! test_student_list_filter; then
        exit 1
    fi
    if ! test_student_list_combination; then
        exit 1
    fi
    echo -e "\n${GREEN}所有测试通过!${NC}"
}

# 执行测试
run_tests