#!/bin/bash

# 通用对象评论功能测试脚本
# 测试评论服务的新增通用对象评论功能

BASE_URL="http://localhost:8080"
TOKEN="your_jwt_token_here"  # 请替换为实际的JWT token

echo "=== 通用对象评论功能测试 ==="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试函数
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4
    
    echo -e "${YELLOW}测试: $description${NC}"
    echo "请求: $method $BASE_URL$endpoint"
    
    if [ "$method" = "POST" ] || [ "$method" = "PUT" ]; then
        response=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X "$method" \
            -H "Authorization: Bearer $TOKEN" \
            -H "Content-Type: application/json" \
            -d "$data" \
            "$BASE_URL$endpoint")
    else
        response=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X "$method" \
            -H "Authorization: Bearer $TOKEN" \
            "$BASE_URL$endpoint")
    fi
    
    # 分离响应体和状态码
    http_status=$(echo "$response" | grep "HTTP_STATUS:" | cut -d: -f2)
    response_body=$(echo "$response" | grep -v "HTTP_STATUS:")
    
    if [ "$http_status" -ge 200 ] && [ "$http_status" -lt 300 ]; then
        echo -e "${GREEN}✓ 成功 (HTTP $http_status)${NC}"
        echo "响应: $response_body"
    else
        echo -e "${RED}✗ 失败 (HTTP $http_status)${NC}"
        echo "响应: $response_body"
    fi
    echo ""
}

# 1. 测试创建新闻评论
echo "1. 测试创建新闻评论"
test_endpoint "POST" "/comments" \
    '{"object_type":"news","object_id":123,"content":"这是一条新闻评论","rating":4.5}' \
    "创建新闻评论"

# 2. 测试创建文章评论
echo "2. 测试创建文章评论"
test_endpoint "POST" "/comments" \
    '{"object_type":"article","object_id":456,"content":"这是一条文章评论","rating":5.0}' \
    "创建文章评论"

# 3. 测试获取新闻评论列表
echo "3. 测试获取新闻评论列表"
test_endpoint "GET" "/comments/object?object_type=news&object_id=123&page=1&pageSize=10" \
    "" \
    "获取新闻评论列表"

# 4. 测试获取文章评论列表
echo "4. 测试获取文章评论列表"
test_endpoint "GET" "/comments/object?object_type=article&object_id=456&page=1&pageSize=10" \
    "" \
    "获取文章评论列表"

# 5. 测试获取新闻评论（带回复）
echo "5. 测试获取新闻评论（带回复）"
test_endpoint "GET" "/comments/object-with-replies?object_type=news&object_id=123&page=1&pageSize=10" \
    "" \
    "获取新闻评论（带回复）"

# 6. 测试获取文章评论（带所有回复）
echo "6. 测试获取文章评论（带所有回复）"
test_endpoint "GET" "/comments/object-with-all-replies?object_type=article&object_id=456&page=1&pageSize=10" \
    "" \
    "获取文章评论（带所有回复）"

# 7. 测试获取新闻评分
echo "7. 测试获取新闻评分"
test_endpoint "GET" "/comments/object-rating?object_type=news&object_id=123" \
    "" \
    "获取新闻评分"

# 8. 测试获取文章评分
echo "8. 测试获取文章评分"
test_endpoint "GET" "/comments/object-rating?object_type=article&object_id=456" \
    "" \
    "获取文章评分"

# 9. 测试向后兼容性 - 创建课程评论
echo "9. 测试向后兼容性 - 创建课程评论"
test_endpoint "POST" "/comments" \
    '{"course_id":789,"content":"这是一条课程评论","rating":4.0}' \
    "创建课程评论（向后兼容）"

# 10. 测试向后兼容性 - 获取课程评论
echo "10. 测试向后兼容性 - 获取课程评论"
test_endpoint "GET" "/comments/course/789?page=1&pageSize=10" \
    "" \
    "获取课程评论（向后兼容）"

echo "=== 测试完成 ==="
echo ""
echo "注意事项："
echo "1. 请确保评论服务已启动并运行在 $BASE_URL"
echo "2. 请将脚本中的 TOKEN 变量替换为有效的JWT token"
echo "3. 如果测试失败，请检查服务日志和网络连接"
echo "4. 建议在测试环境中运行此脚本"
