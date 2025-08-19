#!/bin/bash

# 验证教师认证申请API的脚本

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

# 测试教师认证申请API
 test_teacher_certification() {
    echo "\n测试教师认证申请API..."
    # 替换为有效的用户ID
    USER_ID=1

    # 认证申请数据
    CERT_DATA='{
        "education": "本科",
        "major": "数学",
        "university": "北京大学",
        "experience_years": 5,
        "subjects": ["数学", "物理"],
        "certificate_urls": ["https://example.com/cert1.jpg", "https://example.com/cert2.jpg"],
        "introduction": "我有5年教学经验，擅长数学和物理教学。"
    }'

    # 发送认证申请
    RESPONSE=$(curl -s -X POST "$BASE_URL/teachers/$USER_ID/certification" \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d "$CERT_DATA")

    # 检查响应
    echo "认证申请响应:"
    echo $RESPONSE | jq .

    # 检查是否成功
    SUCCESS=$(echo $RESPONSE | jq -r '.code == 200')
    if [ "$SUCCESS" = "true" ]; then
        echo "\n认证申请成功"
    else
        echo "\n认证申请失败"
        exit 1
    fi
}

# 执行测试
login
if [ $? -eq 0 ]; then
    test_teacher_certification
fi

 echo "\n测试完成"