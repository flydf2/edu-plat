#!/bin/bash
set -e

# 测试评论服务优化

# 1. 运行数据库迁移
cd /System/Volumes/Data/webcode/service-edt-plat/services/comment-service
 echo "Running database migrations..."
 go run cmd/migrate/main.go

# 2. 启动评论服务
 echo "Starting comment service..."
 go run cmd/http/main.go &
 SERVICE_PID=$!

# 等待服务启动
 sleep 5

# 3. 测试创建主评论
 echo "Testing creation of main comment..."
 MAIN_COMMENT_RESPONSE=$(curl -X POST http://localhost:8080/comments -H "Content-Type: application/json" -d '{"course_id": 1, "content": "This is a main comment", "rating": 5}' -H "Authorization: Bearer YOUR_JWT_TOKEN")
 echo "Main comment response: $MAIN_COMMENT_RESPONSE"

# 提取主评论ID
 MAIN_COMMENT_ID=$(echo $MAIN_COMMENT_RESPONSE | jq -r '.data.id')

# 4. 测试创建一级回复
 echo "Testing creation of first-level reply..."
 FIRST_REPLY_RESPONSE=$(curl -X POST http://localhost:8080/comments/replies -H "Content-Type: application/json" -d '{"parent_id": '$MAIN_COMMENT_ID', "content": "This is a first-level reply"}' -H "Authorization: Bearer YOUR_JWT_TOKEN")
 echo "First-level reply response: $FIRST_REPLY_RESPONSE"

# 提取一级回复ID
 FIRST_REPLY_ID=$(echo $FIRST_REPLY_RESPONSE | jq -r '.data.id')

# 5. 测试创建二级回复
 echo "Testing creation of second-level reply..."
 SECOND_REPLY_RESPONSE=$(curl -X POST http://localhost:8080/comments/replies -H "Content-Type: application/json" -d '{"parent_id": '$FIRST_REPLY_ID', "content": "This is a second-level reply"}' -H "Authorization: Bearer YOUR_JWT_TOKEN")
 echo "Second-level reply response: $SECOND_REPLY_RESPONSE"

# 提取二级回复ID
 SECOND_REPLY_ID=$(echo $SECOND_REPLY_RESPONSE | jq -r '.data.id')

# 6. 测试创建三级回复（应该失败）
 echo "Testing creation of third-level reply (should fail)..."
 THIRD_REPLY_RESPONSE=$(curl -X POST http://localhost:8080/comments/replies -H "Content-Type: application/json" -d '{"parent_id": '$SECOND_REPLY_ID', "content": "This should fail"}' -H "Authorization: Bearer YOUR_JWT_TOKEN")
 echo "Third-level reply response: $THIRD_REPLY_RESPONSE"

# 7. 测试获取带所有层级回复的评论
 echo "Testing retrieval of comments with all replies..."
 COMMENTS_WITH_ALL_REPLIES=$(curl -X GET http://localhost:8080/comments/course-with-all-replies/1)
 echo "Comments with all replies: $COMMENTS_WITH_ALL_REPLIES"

# 8. 清理 - 停止服务
 echo "Cleaning up..."
 kill $SERVICE_PID

 echo "Test completed!"