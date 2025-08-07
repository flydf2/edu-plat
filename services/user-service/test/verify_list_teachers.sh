#!/bin/bash

# 验证教师列表API的脚本

# 服务地址
BASE_URL="http://localhost:8080"

# 登录获取token
login() {
    echo "正在登录..."
    RESPONSE=$(curl -s -X POST "$BASE_URL/users/login" \
        -H "Content-Type: application/json" \
        -d '{"username":"admin","password":"admin123"}')

    TOKEN=$(echo $RESPONSE | jq -r '.data.token')

    if [ "$TOKEN" = "null" ]; then
        echo "登录失败: $RESPONSE"
        exit 1
    fi

    echo "登录成功，Token获取完成"
}

# 测试教师列表API
 test_list_teachers() {
    echo "\n测试教师列表API..."
    # 不带参数
    echo "1. 不带参数获取教师列表"
    curl -s -X GET "$BASE_URL/teachers" \
        -H "Authorization: Bearer $TOKEN" \
        | jq .

    # 带分页参数
    echo "\n2. 带分页参数获取教师列表 (第1页，每页5条)"
    curl -s -X GET "$BASE_URL/teachers?page=1&page_size=5" \
        -H "Authorization: Bearer $TOKEN" \
        | jq .

    # 带筛选参数
    echo "\n3. 带筛选参数获取教师列表 (科目: 数学, 位置: 北京)"
    curl -s -X GET "$BASE_URL/teachers?subjects=数学&location=北京" \
        -H "Authorization: Bearer $TOKEN" \
        | jq .

    # 带多个筛选参数
    echo "\n4. 带多个筛选参数获取教师列表 (科目: 数学, 评分>=4.5, 最高时薪<=500)"
    curl -s -X GET "$BASE_URL/teachers?subjects=数学&min_rating=4.5&max_hourly_rate=500" \
        -H "Authorization: Bearer $TOKEN" \
        | jq .
}

# 执行测试
login
if [ $? -eq 0 ]; then
    test_list_teachers
fi

 echo "\n测试完成"