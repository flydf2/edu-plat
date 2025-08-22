#!/bin/bash

# 测试学习进度更新接口的日期时间格式修复

echo "测试学习进度更新接口..."

# 测试数据
COURSE_ID=11
PROGRESS=75
CURRENT_LESSON_ID=123
LAST_STUDY_TIME="2025-08-22T15:39:50.055Z"

echo "课程ID: $COURSE_ID"
echo "进度: $PROGRESS%"
echo "当前课时ID: $CURRENT_LESSON_ID"
echo "最后学习时间: $LAST_STUDY_TIME"

# 构建请求体
REQUEST_BODY=$(cat <<EOF
{
  "progress": $PROGRESS,
  "current_lesson_id": $CURRENT_LESSON_ID,
  "last_study_time": "$LAST_STUDY_TIME"
}
EOF
)

echo "请求体:"
echo "$REQUEST_BODY"

# 发送请求（需要替换为实际的认证token）
echo ""
echo "发送PUT请求到: http://localhost:8080/api/v1/courses/$COURSE_ID/progress"
echo "注意: 需要有效的认证token才能测试"

# 如果需要实际测试，可以取消注释下面的命令
# curl -X PUT \
#   -H "Content-Type: application/json" \
#   -H "Authorization: Bearer YOUR_TOKEN_HERE" \
#   -d "$REQUEST_BODY" \
#   "http://localhost:8080/api/v1/courses/$COURSE_ID/progress"

echo ""
echo "测试完成！"
echo "如果接口返回成功响应而不是日期时间格式错误，说明修复成功。"
