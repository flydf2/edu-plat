# 评论服务 API 更新日志

## 更新时间
2024-01-15

## 更新内容
根据 `/docs/api/comment-service-api-doc.md` 文档更新了 `/src/api/comment.ts` 文件，使其与最新的 API 规范保持一致。

## 主要变更

### 1. 接口类型更新
- **Comment 接口**: 新增 `parent_id` 字段，支持评论层级关系
- **Comment 接口**: 新增 `replies?` 可选字段，支持嵌套回复
- **CommentResponse 接口**: 将 `rating` 和 `stat` 字段改为可选，提高接口兼容性

### 2. 新增接口
- **getCourseCommentsWithReplies**: 获取带回复的课程评论列表
  - 路径: `/api/v1/comments/course-with-replies/:course_id`
  - 功能: 一次性获取课程评论及其回复

- **createReply**: 创建评论回复
  - 路径: `/api/v1/comments/replies`
  - 功能: 创建对现有评论的回复

- **getCommentById**: 获取单个评论详情
  - 路径: `/api/v1/comments/:id`
  - 功能: 根据评论ID获取详细信息

- **getCommentReplies**: 获取评论的回复列表
  - 路径: `/api/v1/comments/:id/replies`
  - 功能: 分页获取指定评论的所有回复

### 3. 接口优化
- **updateComment**: 将 `rating` 参数改为可选，支持仅更新内容
- **getCourseRating**: 更新注释为"获取课程评分统计"，语义更准确

### 4. 新增请求类型
- **CreateReplyRequest**: 创建回复的请求参数类型
  - 包含: course_id, parent_id, content

## 接口列表

| 方法名 | HTTP方法 | 路径 | 描述 |
|--------|----------|------|------|
| getCourseComments | GET | /api/v1/comments/course/:course_id | 获取课程评论 |
| getCourseCommentsWithReplies | GET | /api/v1/comments/course-with-replies/:course_id | 获取带回复的课程评论 |
| createComment | POST | /api/v1/comments | 创建评论 |
| createReply | POST | /api/v1/comments/replies | 创建回复 |
| getUserComments | GET | /api/v1/comments/user | 获取用户评论 |
| getCommentById | GET | /api/v1/comments/:id | 获取单个评论 |
| getCommentReplies | GET | /api/v1/comments/:id/replies | 获取评论回复列表 |
| updateComment | PUT | /api/v1/comments/:id | 更新评论 |
| deleteComment | DELETE | /api/v1/comments/:id | 删除评论 |
| getCourseRating | GET | /api/v1/comments/rating/:course_id | 获取课程评分统计 |

## 使用说明

### 创建评论流程
1. 使用 `createComment` 创建主评论
2. 使用 `createReply` 创建回复评论

### 获取评论数据
1. 使用 `getCourseComments` 获取基础评论列表
2. 使用 `getCourseCommentsWithReplies` 获取包含回复的完整评论列表
3. 使用 `getCommentReplies` 单独获取某评论的回复列表

### 注意事项
- 回复评论的 `parent_id` 必须指向存在的评论ID
- 回复评论的 `rating` 字段为0（回复不支持评分）
- 只有主评论可以包含评分信息