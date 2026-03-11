# 通用对象评论API文档

## 概述

评论服务现已扩展支持对任意对象的评论功能，在保持原有课程评论API完全兼容的前提下，新增了通用对象评论能力。

## 新增功能特性

### 1. 通用对象评论支持
- 支持对任意类型对象的评论（如：课程、新闻、文章、产品等）
- 通过 `object_type` 和 `object_id` 字段标识评论对象
- 保持原有的三级评论结构（主评论、一级回复、二级回复）

### 2. 向后兼容性
- 所有原有的课程评论API保持不变
- 现有数据自动迁移，无需修改前端代码
- 支持同时使用新旧两种方式

## API端点

### 新增的通用对象评论端点

#### 1. 获取对象评论列表
```
GET /comments/object?object_type={type}&object_id={id}&page={page}&pageSize={size}
```

**参数说明：**
- `object_type`: 对象类型（必填），如：course、news、article等
- `object_id`: 对象ID（必填）
- `page`: 页码（可选，默认1）
- `pageSize`: 每页大小（可选，默认10，最大100）

**响应示例：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "object_type": "news",
        "object_id": 123,
        "user_id": 456,
        "content": "这是一条新闻评论",
        "rating": 4.5,
        "created_at": "2024-12-21T10:00:00Z"
      }
    ],
    "total": 1,
    "stat": {
      "average": 4.5,
      "count": 1,
      "five_star": 0,
      "four_star": 1,
      "three_star": 0,
      "two_star": 0,
      "one_star": 0
    },
    "rating": 5
  }
}
```

#### 2. 获取对象评论列表（带一级回复）
```
GET /comments/object-with-replies?object_type={type}&object_id={id}&page={page}&pageSize={size}
```

#### 3. 获取对象评论列表（带所有层级回复）
```
GET /comments/object-with-all-replies?object_type={type}&object_id={id}&page={page}&pageSize={size}
```

#### 4. 获取对象评分
```
GET /comments/object-rating?object_type={type}&object_id={id}
```

### 修改的创建评论端点

#### 创建评论（支持通用对象）
```
POST /comments
```

**请求体示例：**
```json
{
  "object_type": "news",
  "object_id": 123,
  "content": "这是一条新闻评论",
  "rating": 4.5
}
```

**向后兼容的请求体示例：**
```json
{
  "course_id": 456,
  "content": "这是一条课程评论",
  "rating": 4.5
}
```

## 前端使用指南

### TypeScript接口定义

```typescript
// 评论接口
export interface Comment {
  id: number
  object_type?: string        // 对象类型
  object_id?: number          // 对象ID
  course_id: number
  user_id: number
  parent_id: number
  depth?: number              // 评论深度
  content: string
  rating: number
  created_at: string
  updated_at: string
  deleted_at?: string
  user_name?: string
  user_avatar?: string
  replies?: Comment[]
}

// 通用对象评论查询参数
export interface UniversalCommentQuery {
  object_type: string
  object_id: number
  page: number
  pageSize: number
  rating?: number
}

// 通用对象评论创建请求
export interface CreateUniversalCommentRequest {
  object_type: string
  object_id: number
  course_id?: number          // 可选，向后兼容
  parent_id?: number          // 可选，父评论ID
  content: string
  rating: number
}
```

### API方法使用

```typescript
import { commentAPI } from '@/api/comment'

// 1. 获取新闻评论
const getNewsComments = async (newsId: number) => {
  const response = await commentAPI.getNewsComments(newsId, {
    page: 1,
    pageSize: 10
  })
  return response.data
}

// 2. 创建新闻评论
const createNewsComment = async (newsId: number, content: string, rating: number) => {
  const response = await commentAPI.createNewsComment(newsId, {
    content,
    rating
  })
  return response.data
}

// 3. 获取文章评论（带回复）
const getArticleComments = async (articleId: number) => {
  const response = await commentAPI.getUniversalCommentsWithReplies({
    object_type: 'article',
    object_id: articleId,
    page: 1,
    pageSize: 10
  })
  return response.data
}

// 4. 获取产品评论和评分
const getProductCommentsAndRating = async (productId: number) => {
  const [commentsResponse, ratingResponse] = await Promise.all([
    commentAPI.getProductComments(productId, { page: 1, pageSize: 10 }),
    commentAPI.getUniversalRating('product', productId)
  ])
  
  return {
    comments: commentsResponse.data,
    rating: ratingResponse.data
  }
}

// 5. 向后兼容 - 课程评论
const getCourseComments = async (courseId: number) => {
  const response = await commentAPI.getCourseComments(courseId, {
    page: 1,
    pageSize: 10
  })
  return response.data
}
```

### 便捷方法

评论API提供了多种便捷方法，简化常见使用场景：

```typescript
// 新闻评论
commentAPI.getNewsComments(newsId, query)
commentAPI.createNewsComment(newsId, { content, rating })

// 文章评论
commentAPI.getArticleComments(articleId, query)
commentAPI.createArticleComment(articleId, { content, rating })

// 产品评论
commentAPI.getProductComments(productId, query)
commentAPI.createProductComment(productId, { content, rating })

// 通用对象评论
commentAPI.getUniversalComments({ object_type, object_id, ...query })
commentAPI.createUniversalComment({ object_type, object_id, content, rating })
```

## 数据模型更新

### Comment表新增字段
- `object_type`: 对象类型，VARCHAR(50)，默认值'course'
- `object_id`: 对象ID，BIGINT，默认值0
- 新增复合索引：`idx_object_type_id (object_type, object_id)`

### RatingSummary表新增字段
- `object_type`: 对象类型，VARCHAR(50)，默认值'course'
- `object_id`: 对象ID，BIGINT，默认值0
- 新增唯一复合索引：`idx_object_type_id (object_type, object_id)`

## 使用示例

### 1. 对新闻进行评论
```bash
curl -X POST http://localhost:8080/comments \
  -H "Authorization: Bearer {token}" \
  -H "Content-Type: application/json" \
  -d '{
    "object_type": "news",
    "object_id": 123,
    "content": "这篇新闻很有价值",
    "rating": 5.0
  }'
```

### 2. 获取新闻评论列表
```bash
curl "http://localhost:8080/comments/object?object_type=news&object_id=123&page=1&pageSize=10"
```

### 3. 对文章进行评论
```bash
curl -X POST http://localhost:8080/comments \
  -H "Authorization: Bearer {token}" \
  -H "Content-Type: application/json" \
  -d '{
    "object_type": "article",
    "object_id": 789,
    "content": "文章写得很好",
    "rating": 4.0
  }'
```

## 迁移说明

### 自动迁移
- 现有课程评论数据会自动设置 `object_type='course'` 和 `object_id=course_id`
- 现有评分汇总数据会自动设置 `object_type='course'` 和 `object_id=course_id`
- 无需手动修改现有数据

### 手动迁移（如需要）
```sql
-- 更新现有评论数据
UPDATE comment_service_comments 
SET object_type = 'course', object_id = course_id 
WHERE object_type = 'course' AND object_id = 0;

-- 更新现有评分汇总数据
UPDATE comment_service_rating_summaries 
SET object_type = 'course', object_id = course_id 
WHERE object_type = 'course' AND object_id = 0;
```

## 注意事项

1. **对象类型命名规范**：建议使用小写字母和下划线的命名方式，如：course、news、article、product等
2. **对象ID唯一性**：同一对象类型下的对象ID必须唯一
3. **评分限制**：评分范围仍为0-5分，回复评论不参与评分
4. **深度限制**：评论深度仍限制为最大2级（三级评论结构）
5. **权限控制**：所有评论操作仍需要用户认证

## 向后兼容性保证

- 所有原有的课程评论API端点保持不变
- 原有的请求和响应格式完全兼容
- 现有前端代码无需修改即可继续使用
- 可以逐步迁移到新的通用对象评论API

## 前端集成建议

### 1. 渐进式迁移
```typescript
// 原有代码保持不变
const courseComments = await commentAPI.getCourseComments(courseId, query)

// 新功能可以逐步添加
const newsComments = await commentAPI.getNewsComments(newsId, query)
```

### 2. 组件复用
```typescript
// 可以创建通用的评论组件
interface CommentComponentProps {
  objectType: string
  objectId: number
  onCommentCreated?: (comment: Comment) => void
}

const CommentComponent: React.FC<CommentComponentProps> = ({
  objectType,
  objectId,
  onCommentCreated
}) => {
  // 使用通用API
  const getComments = () => commentAPI.getUniversalComments({
    object_type: objectType,
    object_id: objectId,
    page: 1,
    pageSize: 10
  })
  
  // 组件实现...
}
```

### 3. 类型安全
```typescript
// 定义支持的对象类型
type SupportedObjectType = 'course' | 'news' | 'article' | 'product' | 'video'

// 类型安全的评论创建
const createComment = async (
  objectType: SupportedObjectType,
  objectId: number,
  content: string,
  rating: number
) => {
  return commentAPI.createUniversalComment({
    object_type: objectType,
    object_id: objectId,
    content,
    rating
  })
}
```
