#!/bin/bash

# Dashboard API 测试脚本

set -e

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
BASE_URL="http://localhost:8097"
QUERY_BASE_URL="http://localhost:8097/query"

echo -e "${BLUE}🔍 Dashboard API 测试开始${NC}"
echo "=================================="
echo -e "${YELLOW}测试目标: $QUERY_BASE_URL${NC}"
echo ""

# 设置时间范围（最近24小时）
current_time=$(date +%s)
start_time=$((current_time - 24 * 60 * 60))
end_time=$current_time

echo -e "${BLUE}📋 测试时间范围${NC}"
echo "----------------------------------"
echo -e "${YELLOW}开始时间: $start_time ($(date -d @$start_time))${NC}"
echo -e "${YELLOW}结束时间: $end_time ($(date -d @$end_time))${NC}"
echo ""

# 测试统计信息接口
echo -e "${BLUE}📋 测试统计信息接口${NC}"
echo "----------------------------------"
echo -e "${YELLOW}测试 /query/analytics/statistics...${NC}"

statistics_response=$(curl -s "$QUERY_BASE_URL/analytics/statistics?startTimeFrom=$start_time&startTimeTo=$end_time")
statistics_code=$(echo "$statistics_response" | jq -r '.code')

if [ "$statistics_code" = "200" ]; then
    echo -e "${GREEN}✅ 统计信息接口正常${NC}"
    echo "响应数据:"
    echo "$statistics_response" | jq .
else
    echo -e "${RED}❌ 统计信息接口异常 (状态码: $statistics_code)${NC}"
    echo "响应内容: $statistics_response"
fi

echo ""

# 测试服务统计接口
echo -e "${BLUE}📋 测试服务统计接口${NC}"
echo "----------------------------------"
echo -e "${YELLOW}测试 /query/analytics/services...${NC}"

services_response=$(curl -s "$QUERY_BASE_URL/analytics/services?startTimeFrom=$start_time&startTimeTo=$end_time")
services_code=$(echo "$services_response" | jq -r '.code')

if [ "$services_code" = "200" ]; then
    echo -e "${GREEN}✅ 服务统计接口正常${NC}"
    echo "响应数据:"
    echo "$services_response" | jq .
else
    echo -e "${RED}❌ 服务统计接口异常 (状态码: $services_code)${NC}"
    echo "响应内容: $services_response"
fi

echo ""

# 测试服务拓扑接口
echo -e "${BLUE}📋 测试服务拓扑接口${NC}"
echo "----------------------------------"
echo -e "${YELLOW}测试 /query/analytics/topology...${NC}"

topology_response=$(curl -s "$QUERY_BASE_URL/analytics/topology?startTimeFrom=$start_time&startTimeTo=$end_time")
topology_code=$(echo "$topology_response" | jq -r '.code')

if [ "$topology_code" = "200" ]; then
    echo -e "${GREEN}✅ 服务拓扑接口正常${NC}"
    echo "响应数据:"
    echo "$topology_response" | jq .
else
    echo -e "${RED}❌ 服务拓扑接口异常 (状态码: $topology_code)${NC}"
    echo "响应内容: $topology_response"
fi

echo ""

# 测试时序数据接口
echo -e "${BLUE}📋 测试时序数据接口${NC}"
echo "----------------------------------"

metrics=("pv" "uv" "duration" "error_rate" "success_rate")

for metric in "${metrics[@]}"; do
    echo -e "${YELLOW}测试 /query/analytics/timeseries (metric: $metric)...${NC}"
    
    timeseries_response=$(curl -s "$QUERY_BASE_URL/analytics/timeseries?metric=$metric&startTimeFrom=$start_time&startTimeTo=$end_time&interval=1h")
    timeseries_code=$(echo "$timeseries_response" | jq -r '.code')
    
    if [ "$timeseries_code" = "200" ]; then
        echo -e "${GREEN}✅ $metric 时序数据接口正常${NC}"
        data_points=$(echo "$timeseries_response" | jq -r '.data.points | length')
        echo "数据点数: $data_points"
    else
        echo -e "${RED}❌ $metric 时序数据接口异常 (状态码: $timeseries_code)${NC}"
        echo "响应内容: $timeseries_response"
    fi
    
    echo ""
done

# 测试综合统计接口
echo -e "${BLUE}📋 测试综合统计接口${NC}"
echo "----------------------------------"
echo -e "${YELLOW}测试 /api/v1/analytics/comprehensive...${NC}"

comprehensive_response=$(curl -s "$BASE_URL/api/v1/analytics/comprehensive?startTimeFrom=$start_time&startTimeTo=$end_time")
comprehensive_code=$(echo "$comprehensive_response" | jq -r '.code')

if [ "$comprehensive_code" = "200" ]; then
    echo -e "${GREEN}✅ 综合统计接口正常${NC}"
    echo "响应数据:"
    echo "$comprehensive_response" | jq .
else
    echo -e "${RED}❌ 综合统计接口异常 (状态码: $comprehensive_code)${NC}"
    echo "响应内容: $comprehensive_response"
fi

echo ""

echo -e "${BLUE}🎉 Dashboard API 测试完成${NC}"
echo "=================================="
echo -e "${GREEN}如果所有接口都正常，前端应该能够正确获取和显示数据${NC}"
echo -e "${YELLOW}如果某些接口异常，请检查后端日志和配置${NC}"
