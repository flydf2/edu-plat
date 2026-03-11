#!/bin/bash

# Trace Service API 测试脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
BASE_URL="http://localhost:8097"
API_VERSION="v1"
QUERY_BASE_URL="http://localhost:8097/query"

# 测试结果统计
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# 测试计数器
increment_test() {
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
}

increment_pass() {
    PASSED_TESTS=$((PASSED_TESTS + 1))
}

increment_fail() {
    FAILED_TESTS=$((FAILED_TESTS + 1))
}

# 打印测试结果
print_result() {
    local test_name="$1"
    local status="$2"
    local message="$3"
    
    if [ "$status" = "PASS" ]; then
        echo -e "${GREEN}✅ PASS${NC} - $test_name: $message"
        increment_pass
    else
        echo -e "${RED}❌ FAIL${NC} - $test_name: $message"
        increment_fail
    fi
}

# 打印测试标题
print_title() {
    echo -e "\n${BLUE}🔍 $1${NC}"
    echo "=================================="
}

# 打印测试小节
print_section() {
    echo -e "\n${YELLOW}📋 $1${NC}"
    echo "----------------------------------"
}

# 健康检查测试
test_health() {
    print_section "健康检查"
    
    increment_test
    if curl -s "$BASE_URL/health" | grep -q "status"; then
        print_result "健康检查" "PASS" "服务正常运行"
    else
        print_result "健康检查" "FAIL" "服务无响应或格式错误"
    fi
    
    increment_test
    if curl -s "$BASE_URL/metrics" | grep -q "go_"; then
        print_result "指标接口" "PASS" "指标数据正常"
    else
        print_result "指标接口" "FAIL" "指标数据异常"
    fi
}

# 链路追踪接口测试
test_trace_apis() {
    print_section "链路追踪接口"
    
    # 创建测试链路
    increment_test
    local trace_response=$(curl -s -X POST "$BASE_URL/api/$API_VERSION/traces" \
        -H "Content-Type: application/json" \
        -d '{
            "serviceName": "test-service",
            "operationName": "test-operation",
            "tags": {
                "test": true,
                "timestamp": "'$(date +%s)'"
            }
        }')
    
    if echo "$trace_response" | grep -q "traceId"; then
        local trace_id=$(echo "$trace_response" | grep -o '"traceId":"[^"]*"' | cut -d'"' -f4)
        print_result "创建链路" "PASS" "链路ID: $trace_id"
        
        # 测试获取链路详情
        increment_test
        if curl -s "$BASE_URL/api/$API_VERSION/traces/$trace_id" | grep -q "traceId"; then
            print_result "获取链路详情" "PASS" "成功获取链路信息"
        else
            print_result "获取链路详情" "FAIL" "无法获取链路信息"
        fi
        
        # 测试完成链路
        increment_test
        if curl -s -X POST "$BASE_URL/api/$API_VERSION/traces/$trace_id/finish" \
            -H "Content-Type: application/json" \
            -d '{"status": "success"}' | grep -q "200"; then
            print_result "完成链路" "PASS" "链路状态更新成功"
        else
            print_result "完成链路" "FAIL" "链路状态更新失败"
        fi
        
        # 测试查询链路列表
        increment_test
        local current_time=$(date +%s)
        local one_hour_ago=$((current_time - 3600))
        if curl -s "$BASE_URL/api/$API_VERSION/traces?startTimeFrom=$one_hour_ago&startTimeTo=$current_time&page=1&pageSize=10" | grep -q "traces"; then
            print_result "查询链路列表" "PASS" "成功查询链路列表"
        else
            print_result "查询链路列表" "FAIL" "查询链路列表失败"
        fi
        
    else
        print_result "创建链路" "FAIL" "创建链路失败: $trace_response"
    fi
}

# 跨度管理接口测试
test_span_apis() {
    print_section "跨度管理接口"
    
    # 先创建一个链路
    local trace_response=$(curl -s -X POST "$BASE_URL/api/$API_VERSION/traces" \
        -H "Content-Type: application/json" \
        -d '{
            "serviceName": "test-service",
            "operationName": "test-operation",
            "tags": {"test": true}
        }')
    
    local trace_id=$(echo "$trace_response" | grep -o '"traceId":"[^"]*"' | cut -d'"' -f4)
    
    if [ -n "$trace_id" ]; then
        # 创建跨度
        increment_test
        local span_response=$(curl -s -X POST "$BASE_URL/api/$API_VERSION/spans" \
            -H "Content-Type: application/json" \
            -d "{
                \"traceId\": \"$trace_id\",
                \"serviceName\": \"test-service\",
                \"operationName\": \"test-span\",
                \"tags\": {\"type\": \"test\"}
            }")
        
        if echo "$span_response" | grep -q "spanId"; then
            local span_id=$(echo "$span_response" | grep -o '"spanId":"[^"]*"' | cut -d'"' -f4)
            print_result "创建跨度" "PASS" "跨度ID: $span_id"
            
            # 测试获取跨度详情
            increment_test
            if curl -s "$BASE_URL/api/$API_VERSION/spans/$span_id" | grep -q "spanId"; then
                print_result "获取跨度详情" "PASS" "成功获取跨度信息"
            else
                print_result "获取跨度详情" "FAIL" "无法获取跨度信息"
            fi
            
            # 测试完成跨度
            increment_test
            if curl -s -X POST "$BASE_URL/api/$API_VERSION/spans/$span_id/finish" \
                -H "Content-Type: application/json" \
                -d '{"status": "success"}' | grep -q "200"; then
                print_result "完成跨度" "PASS" "跨度状态更新成功"
            else
                print_result "完成跨度" "FAIL" "跨度状态更新失败"
            fi
            
            # 测试获取链路的跨度列表
            increment_test
            if curl -s "$BASE_URL/api/$API_VERSION/traces/$trace_id/spans" | grep -q "spanId"; then
                print_result "获取链路跨度列表" "PASS" "成功获取跨度列表"
            else
                print_result "获取链路跨度列表" "FAIL" "获取跨度列表失败"
            fi
            
        else
            print_result "创建跨度" "FAIL" "创建跨度失败: $span_response"
        fi
        
        # 完成链路
        curl -s -X POST "$BASE_URL/api/$API_VERSION/traces/$trace_id/finish" \
            -H "Content-Type: application/json" \
            -d '{"status": "success"}' > /dev/null
    fi
}

# 统计分析接口测试
test_analytics_apis() {
    print_section "统计分析接口"
    
    local current_time=$(date +%s)
    local one_hour_ago=$((current_time - 3600))
    
    # 测试获取统计信息
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/analytics/statistics?startTimeFrom=$one_hour_ago&startTimeTo=$current_time" | grep -q "totalTraces"; then
        print_result "获取统计信息" "PASS" "成功获取统计信息"
    else
        print_result "获取统计信息" "FAIL" "获取统计信息失败"
    fi
    
    # 测试获取服务统计
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/analytics/services?startTimeFrom=$one_hour_ago&startTimeTo=$current_time" | grep -q "serviceName"; then
        print_result "获取服务统计" "PASS" "成功获取服务统计"
    else
        print_result "获取服务统计" "FAIL" "获取服务统计失败"
    fi
    
    # 测试获取服务拓扑
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/analytics/topology?startTimeFrom=$one_hour_ago&startTimeTo=$current_time" | grep -q "services"; then
        print_result "获取服务拓扑" "PASS" "成功获取服务拓扑"
    else
        print_result "获取服务拓扑" "FAIL" "获取服务拓扑失败"
    fi
    
    # 测试获取时序数据
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/analytics/timeseries?metric=duration&startTimeFrom=$one_hour_ago&startTimeTo=$current_time&interval=1h" | grep -q "metricName"; then
        print_result "获取时序数据" "PASS" "成功获取时序数据"
    else
        print_result "获取时序数据" "FAIL" "获取时序数据失败"
    fi
    
    # 测试获取综合统计
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/analytics/comprehensive?startTimeFrom=$one_hour_ago&startTimeTo=$current_time" | grep -q "overview"; then
        print_result "获取综合统计" "PASS" "成功获取综合统计"
    else
        print_result "获取综合统计" "FAIL" "获取综合统计失败"
    fi
}

# 查询接口测试（无需认证）
test_query_apis() {
    print_section "查询接口（无需认证）"
    
    local current_time=$(date +%s)
    local one_hour_ago=$((current_time - 3600))
    
    # 测试查询链路列表
    increment_test
    if curl -s "$QUERY_BASE_URL/traces?startTimeFrom=$one_hour_ago&startTimeTo=$current_time&page=1&pageSize=10" | grep -q "traces"; then
        print_result "查询链路列表" "PASS" "成功查询链路列表"
    else
        print_result "查询链路列表" "FAIL" "查询链路列表失败"
    fi
    
    # 测试查询跨度列表
    increment_test
    if curl -s "$QUERY_BASE_URL/spans?startTimeFrom=$one_hour_ago&startTimeTo=$current_time&page=1&pageSize=10" | grep -q "spans"; then
        print_result "查询跨度列表" "PASS" "成功查询跨度列表"
    else
        print_result "查询跨度列表" "FAIL" "查询跨度列表失败"
    fi
    
    # 测试查询统计信息
    increment_test
    if curl -s "$QUERY_BASE_URL/analytics/statistics?startTimeFrom=$one_hour_ago&startTimeTo=$current_time" | grep -q "totalTraces"; then
        print_result "查询统计信息" "PASS" "成功查询统计信息"
    else
        print_result "查询统计信息" "FAIL" "查询统计信息失败"
    fi
    
    # 测试查询服务拓扑
    increment_test
    if curl -s "$QUERY_BASE_URL/analytics/topology?startTimeFrom=$one_hour_ago&startTimeTo=$current_time" | grep -q "services"; then
        print_result "查询服务拓扑" "PASS" "成功查询服务拓扑"
    else
        print_result "查询服务拓扑" "FAIL" "查询服务拓扑失败"
    fi
}

# SDK 接口测试
test_sdk_apis() {
    print_section "SDK 快速接入接口"
    
    # 测试开始追踪
    increment_test
    local trace_response=$(curl -s -X POST "$BASE_URL/sdk/trace/start" \
        -H "Content-Type: application/json" \
        -d '{
            "serviceName": "test-sdk-service",
            "operationName": "test-sdk-operation",
            "tags": {"sdk": true}
        }')
    
    if echo "$trace_response" | grep -q "traceId"; then
        local trace_id=$(echo "$trace_response" | grep -o '"traceId":"[^"]*"' | cut -d'"' -f4)
        print_result "SDK 开始追踪" "PASS" "追踪ID: $trace_id"
        
        # 测试完成追踪
        increment_test
        if curl -s -X POST "$BASE_URL/sdk/trace/$trace_id/finish" \
            -H "Content-Type: application/json" \
            -d '{"status": "success"}' | grep -q "200"; then
            print_result "SDK 完成追踪" "PASS" "追踪完成成功"
        else
            print_result "SDK 完成追踪" "FAIL" "追踪完成失败"
        fi
        
    else
        print_result "SDK 开始追踪" "FAIL" "开始追踪失败: $trace_response"
    fi
}

# 错误处理测试
test_error_handling() {
    print_section "错误处理测试"
    
    # 测试无效的链路ID
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/traces/invalid-id" | grep -q "404"; then
        print_result "无效链路ID处理" "PASS" "正确返回404错误"
    else
        print_result "无效链路ID处理" "FAIL" "未正确处理无效ID"
    fi
    
    # 测试无效的跨度ID
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/spans/invalid-id" | grep -q "404"; then
        print_result "无效跨度ID处理" "PASS" "正确返回404错误"
    else
        print_result "无效跨度ID处理" "FAIL" "未正确处理无效ID"
    fi
    
    # 测试缺少必需参数
    increment_test
    if curl -s "$BASE_URL/api/$API_VERSION/analytics/statistics" | grep -q "400"; then
        print_result "缺少必需参数处理" "PASS" "正确返回400错误"
    else
        print_result "缺少必需参数处理" "FAIL" "未正确处理缺少参数"
    fi
}

# 性能测试
test_performance() {
    print_section "性能测试"
    
    local current_time=$(date +%s)
    local one_hour_ago=$((current_time - 3600))
    
    # 测试批量查询性能
    increment_test
    local start_time=$(date +%s%3N)
    curl -s "$BASE_URL/api/$API_VERSION/traces?startTimeFrom=$one_hour_ago&startTimeTo=$current_time&page=1&pageSize=100" > /dev/null
    local end_time=$(date +%s%3N)
    local duration=$((end_time - start_time))
    
    if [ $duration -lt 1000 ]; then
        print_result "批量查询性能" "PASS" "查询耗时: ${duration}ms"
    else
        print_result "批量查询性能" "FAIL" "查询耗时过长: ${duration}ms"
    fi
    
    # 测试统计查询性能
    increment_test
    start_time=$(date +%s%3N)
    curl -s "$BASE_URL/api/$API_VERSION/analytics/comprehensive?startTimeFrom=$one_hour_ago&startTimeTo=$current_time" > /dev/null
    end_time=$(date +%s%3N)
    duration=$((end_time - start_time))
    
    if [ $duration -lt 2000 ]; then
        print_result "综合统计性能" "PASS" "查询耗时: ${duration}ms"
    else
        print_result "综合统计性能" "FAIL" "查询耗时过长: ${duration}ms"
    fi
}

# 主测试函数
main() {
    echo -e "${BLUE}🚀 Trace Service API 测试开始${NC}"
    echo "=================================="
    echo -e "${YELLOW}测试目标: $BASE_URL${NC}"
    echo -e "${YELLOW}开始时间: $(date)${NC}"
    echo ""
    
    # 检查服务是否运行
    if ! curl -s "$BASE_URL/health" > /dev/null; then
        echo -e "${RED}❌ 错误: Trace Service 未运行或无法访问${NC}"
        echo "请确保服务在 $BASE_URL 上运行"
        exit 1
    fi
    
    # 运行所有测试
    test_health
    test_trace_apis
    test_span_apis
    test_analytics_apis
    test_query_apis
    test_sdk_apis
    test_error_handling
    test_performance
    
    # 打印测试结果摘要
    echo -e "\n${BLUE}📊 测试结果摘要${NC}"
    echo "=================================="
    echo -e "${GREEN}✅ 通过: $PASSED_TESTS${NC}"
    echo -e "${RED}❌ 失败: $FAILED_TESTS${NC}"
    echo -e "${BLUE}📋 总计: $TOTAL_TESTS${NC}"
    
    if [ $FAILED_TESTS -eq 0 ]; then
        echo -e "\n${GREEN}🎉 所有测试通过！${NC}"
        exit 0
    else
        echo -e "\n${RED}⚠️  有 $FAILED_TESTS 个测试失败${NC}"
        exit 1
    fi
}

# 运行测试
main "$@"
