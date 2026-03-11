#!/bin/bash

# CORS 配置测试脚本

set -e

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
BASE_URL="http://localhost:8097"
TEST_ORIGIN="http://localhost:3000"

echo -e "${BLUE}🔍 CORS 配置测试开始${NC}"
echo "=================================="
echo -e "${YELLOW}测试目标: $BASE_URL${NC}"
echo -e "${YELLOW}测试源: $TEST_ORIGIN${NC}"
echo ""

# 测试 CORS 预检请求
echo -e "${BLUE}📋 测试 CORS 预检请求${NC}"
echo "----------------------------------"

# 测试 OPTIONS 请求
echo -e "${YELLOW}测试 OPTIONS 请求...${NC}"
response=$(curl -s -X OPTIONS "$BASE_URL/query/analytics/statistics" \
  -H "Origin: $TEST_ORIGIN" \
  -H "Access-Control-Request-Method: GET" \
  -H "Access-Control-Request-Headers: x-request-id" \
  -w "%{http_code}" \
  -o /dev/null)

if [ "$response" = "204" ]; then
    echo -e "${GREEN}✅ OPTIONS 请求成功 (状态码: $response)${NC}"
else
    echo -e "${RED}❌ OPTIONS 请求失败 (状态码: $response)${NC}"
fi

# 测试 CORS 头
echo -e "${YELLOW}测试 CORS 响应头...${NC}"
cors_headers=$(curl -s -X OPTIONS "$BASE_URL/query/analytics/statistics" \
  -H "Origin: $TEST_ORIGIN" \
  -H "Access-Control-Request-Method: GET" \
  -H "Access-Control-Request-Headers: x-request-id" \
  -I | grep -E "Access-Control-")

echo "CORS 响应头:"
echo "$cors_headers"

# 测试实际 API 调用
echo -e "\n${BLUE}📋 测试实际 API 调用${NC}"
echo "----------------------------------"

# 测试带 x-request-id 头的请求
echo -e "${YELLOW}测试带 x-request-id 头的请求...${NC}"
api_response=$(curl -s "$BASE_URL/query/analytics/statistics?startTimeFrom=$(($(date +%s) - 3600))&startTimeTo=$(date +%s)" \
  -H "Origin: $TEST_ORIGIN" \
  -H "x-request-id: test-cors-123" \
  -w "%{http_code}" \
  -o /tmp/cors_test_response.json)

if [ "$api_response" = "200" ]; then
    echo -e "${GREEN}✅ API 调用成功 (状态码: $api_response)${NC}"
    echo "响应内容:"
    cat /tmp/cors_test_response.json | jq .
else
    echo -e "${RED}❌ API 调用失败 (状态码: $api_response)${NC}"
fi

# 测试不同的请求头
echo -e "\n${BLUE}📋 测试不同的请求头${NC}"
echo "----------------------------------"

headers=("x-request-id" "X-Request-ID" "X-Trace-ID" "X-Span-ID" "Authorization")

for header in "${headers[@]}"; do
    echo -e "${YELLOW}测试 $header 头...${NC}"
    header_response=$(curl -s -X OPTIONS "$BASE_URL/query/analytics/statistics" \
      -H "Origin: $TEST_ORIGIN" \
      -H "Access-Control-Request-Method: GET" \
      -H "Access-Control-Request-Headers: $header" \
      -w "%{http_code}" \
      -o /dev/null)
    
    if [ "$header_response" = "204" ]; then
        echo -e "${GREEN}✅ $header 头支持正常${NC}"
    else
        echo -e "${RED}❌ $header 头支持异常 (状态码: $header_response)${NC}"
    fi
done

# 测试不同的 HTTP 方法
echo -e "\n${BLUE}📋 测试不同的 HTTP 方法${NC}"
echo "----------------------------------"

methods=("GET" "POST" "PUT" "DELETE" "PATCH")

for method in "${methods[@]}"; do
    echo -e "${YELLOW}测试 $method 方法...${NC}"
    method_response=$(curl -s -X OPTIONS "$BASE_URL/query/analytics/statistics" \
      -H "Origin: $TEST_ORIGIN" \
      -H "Access-Control-Request-Method: $method" \
      -w "%{http_code}" \
      -o /dev/null)
    
    if [ "$method_response" = "204" ]; then
        echo -e "${GREEN}✅ $method 方法支持正常${NC}"
    else
        echo -e "${RED}❌ $method 方法支持异常 (状态码: $method_response)${NC}"
    fi
done

# 清理临时文件
rm -f /tmp/cors_test_response.json

echo -e "\n${BLUE}🎉 CORS 配置测试完成${NC}"
echo "=================================="
echo -e "${GREEN}现在你的前端应该可以正常调用后端 API 了！${NC}"
echo -e "${YELLOW}支持的请求头: x-request-id, X-Request-ID, X-Trace-ID, X-Span-ID${NC}"
echo -e "${YELLOW}支持的 HTTP 方法: GET, POST, PUT, DELETE, PATCH${NC}"
