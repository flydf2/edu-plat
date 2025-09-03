#!/bin/bash

# 测试认证端点的脚本
# 用于验证GET请求不需要认证，POST/PUT/DELETE请求需要认证

BASE_URL="http://localhost:8098/api/v1"
echo "测试认证端点 - 基础URL: $BASE_URL"
echo "=================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试函数
test_endpoint() {
    local method=$1
    local endpoint=$2
    local description=$3
    local expected_auth=$4
    
    echo -e "\n${YELLOW}测试: $description${NC}"
    echo "端点: $method $endpoint"
    
    if [ "$method" = "GET" ]; then
        # GET请求不需要认证
        response=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X GET "$BASE_URL$endpoint")
    else
        # 其他请求需要认证（应该返回401）
        response=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d '{"test": "data"}')
    fi
    
    # 提取HTTP状态码
    http_status=$(echo "$response" | grep "HTTP_STATUS:" | cut -d: -f2)
    response_body=$(echo "$response" | grep -v "HTTP_STATUS:")
    
    if [ "$method" = "GET" ]; then
        if [ "$http_status" = "200" ] || [ "$http_status" = "404" ]; then
            echo -e "${GREEN}✓ GET请求成功（无需认证）${NC}"
            echo "状态码: $http_status"
        else
            echo -e "${RED}✗ GET请求失败${NC}"
            echo "状态码: $http_status"
            echo "响应: $response_body"
        fi
    else
        if [ "$http_status" = "401" ]; then
            echo -e "${GREEN}✓ $method请求正确要求认证${NC}"
            echo "状态码: $http_status"
        else
            echo -e "${RED}✗ $method请求认证检查失败${NC}"
            echo "状态码: $http_status"
            echo "响应: $response_body"
        fi
    fi
}

# 检查服务是否运行
echo "检查服务状态..."
if ! curl -s "$BASE_URL/../health" > /dev/null; then
    echo -e "${RED}错误: 服务未运行或无法访问${NC}"
    echo "请确保服务已启动并监听在端口8098"
    exit 1
fi

echo -e "${GREEN}服务运行正常${NC}"

# 测试机构相关端点
echo -e "\n${YELLOW}=== 测试机构端点 ===${NC}"

test_endpoint "GET" "/institutions" "获取机构列表" "no_auth"
test_endpoint "GET" "/institutions/1" "获取机构详情" "no_auth"
test_endpoint "GET" "/institutions/hot" "获取热门机构" "no_auth"
test_endpoint "GET" "/institutions/recommended" "获取推荐机构" "no_auth"
test_endpoint "GET" "/institutions/statistics" "获取机构统计" "no_auth"

test_endpoint "POST" "/institutions" "创建机构" "auth_required"
test_endpoint "PUT" "/institutions/1" "更新机构" "auth_required"
test_endpoint "DELETE" "/institutions/1" "删除机构" "auth_required"

# 测试课程相关端点
echo -e "\n${YELLOW}=== 测试课程端点 ===${NC}"

test_endpoint "GET" "/courses" "获取课程列表" "no_auth"
test_endpoint "GET" "/courses/1" "获取课程详情" "no_auth"
test_endpoint "GET" "/courses/hot" "获取热门课程" "no_auth"
test_endpoint "GET" "/courses/recommended" "获取推荐课程" "no_auth"
test_endpoint "GET" "/courses/statistics" "获取课程统计" "no_auth"

test_endpoint "POST" "/courses" "创建课程" "auth_required"
test_endpoint "PUT" "/courses/1" "更新课程" "auth_required"
test_endpoint "DELETE" "/courses/1" "删除课程" "auth_required"

# 测试课时相关端点
echo -e "\n${YELLOW}=== 测试课时端点 ===${NC}"

test_endpoint "GET" "/lessons" "获取课时列表" "no_auth"
test_endpoint "GET" "/lessons/1" "获取课时详情" "no_auth"
test_endpoint "GET" "/lessons/course/1" "获取课程课时列表" "no_auth"
test_endpoint "GET" "/lessons/statistics" "获取课时统计" "no_auth"

test_endpoint "POST" "/lessons" "创建课时" "auth_required"
test_endpoint "PUT" "/lessons/1" "更新课时" "auth_required"
test_endpoint "DELETE" "/lessons/1" "删除课时" "auth_required"

echo -e "\n${GREEN}测试完成！${NC}"
echo -e "\n总结："
echo "- GET请求应该成功（无需认证）"
echo "- POST/PUT/DELETE请求应该返回401（需要认证）"
echo "- 如果看到401状态码，说明认证中间件工作正常"
