# 评论API更新说明

## 更新概述

**更新时间**: 2024年12月21日  
**更新目的**: 扩展评论API支持通用对象评论功能  
**更新文件**: `frontend/src/api/comment.ts`  
**新增文件**: `frontend/src/api/comment-examples.ts`  

## 主要更新内容

### 1. 接口类型扩展

#### Comment接口新增字段
```typescript
export interface Comment {
  // 原有字段...
  object_type?: string        // 新增：对象类型
  object_id?: number          // 新增：对象ID
  depth?: number              // 新增：评论深度
  // 其他字段...
}
```

#### 新增接口类型
- `UniversalCommentQuery` - 通用对象评论查询参数
- `CreateUniversalCommentRequest` - 通用对象评论创建请求
- `UniversalRatingResponse` - 通用对象评分统计响应

### 2. 新增API方法

#### 通用对象评论API
```typescript
// 创建通用对象评论
createUniversalComment(data: CreateUniversalCommentRequest)

// 获取通用对象评论列表
getUniversalComments(query: UniversalCommentQuery)

// 获取通用对象评论列表（带一级回复）
getUniversalCommentsWithReplies(query: UniversalCommentQuery)

// 获取通用对象评论列表（带所有层级回复）
getUniversalCommentsWithAllReplies(query: UniversalCommentQuery)

// 获取通用对象评分统计
getUniversalRating(objectType: string, objectId: number)
```

#### 便捷方法
```typescript
// 新闻评论
getNewsComments(newsId: number, query: CommentQuery)
createNewsComment(newsId: number, data: { content: string; rating: number })

// 文章评论
getArticleComments(articleId: number, query: CommentQuery)
createArticleComment(articleId: number, data: { content: string; rating: number })

// 产品评论
getProductComments(productId: number, query: CommentQuery)
createProductComment(productId: number, data: { content: string; rating: number })
```

### 3. 向后兼容性

所有原有的API方法保持不变：
- `getCourseComments()` - 获取课程评论
- `createComment()` - 创建课程评论
- `getCourseRating()` - 获取课程评分
- 其他原有方法...

## 使用方式

### 1. 基本使用

```typescript
import { commentAPI } from '@/api/comment'

// 获取新闻评论
const newsComments = await commentAPI.getNewsComments(123, {
  page: 1,
  pageSize: 10
})

// 创建新闻评论
const newComment = await commentAPI.createNewsComment(123, {
  content: '这篇新闻很有价值',
  rating: 5.0
})
```

### 2. 通用对象评论

```typescript
// 获取任意对象的评论
const comments = await commentAPI.getUniversalComments({
  object_type: 'video',
  object_id: 456,
  page: 1,
  pageSize: 10
})

// 创建任意对象的评论
const comment = await commentAPI.createUniversalComment({
  object_type: 'video',
  object_id: 456,
  content: '视频很精彩',
  rating: 4.7
})
```

### 3. 向后兼容

```typescript
// 原有代码无需修改
const courseComments = await commentAPI.getCourseComments(courseId, {
  page: 1,
  pageSize: 10
})

const courseComment = await commentAPI.createComment({
  course_id: courseId,
  content: '课程内容很实用',
  rating: 4.8
})
```

## 支持的对象类型

### 预定义对象类型
- `course` - 课程
- `news` - 新闻
- `article` - 文章
- `product` - 产品
- `video` - 视频

### 自定义对象类型
可以传入任意字符串作为对象类型，建议使用小写字母和下划线的命名方式。

## 错误处理

```typescript
try {
  const comments = await commentAPI.getNewsComments(newsId, query)
  // 处理成功响应
} catch (error) {
  // 处理错误
  console.error('获取评论失败:', error)
}
```

## 性能优化

### 1. 并发请求
```typescript
// 同时获取评论和评分
const [commentsResponse, ratingResponse] = await Promise.all([
  commentAPI.getProductComments(productId, query),
  commentAPI.getUniversalRating('product', productId)
])
```

### 2. 分页查询
```typescript
// 使用分页避免一次性加载过多数据
const comments = await commentAPI.getUniversalComments({
  object_type: 'article',
  object_id: articleId,
  page: 1,
  pageSize: 20  // 合理的页面大小
})
```

## 测试和验证

### 1. 使用示例文件
```typescript
import { runExamples } from '@/api/comment-examples'

// 运行所有示例
await runExamples()
```

### 2. 单元测试
```typescript
// 测试新的API方法
describe('Universal Comment API', () => {
  it('should create news comment', async () => {
    const result = await commentAPI.createNewsComment(123, {
      content: '测试评论',
      rating: 4.5
    })
    expect(result.code).toBe(200)
  })
})
```

## 迁移指南

### 1. 渐进式迁移
- 保持现有代码不变
- 逐步添加新功能
- 测试验证后再替换

### 2. 代码重构
```typescript
// 原有代码
const courseComments = await commentAPI.getCourseComments(courseId, query)

// 可以重构为（可选）
const courseComments = await commentAPI.getUniversalComments({
  object_type: 'course',
  object_id: courseId,
  ...query
})
```

### 3. 组件更新
```typescript
// 更新组件props
interface CommentComponentProps {
  objectType: string
  objectId: number
  // 其他props...
}

// 使用通用API
const getComments = () => commentAPI.getUniversalComments({
  object_type: objectType,
  object_id: objectId,
  page: 1,
  pageSize: 10
})
```

## 注意事项

1. **类型安全**: 使用TypeScript接口确保类型安全
2. **错误处理**: 所有API调用都应该包含适当的错误处理
3. **权限验证**: 确保在调用API前验证用户权限
4. **性能考虑**: 合理使用分页和缓存
5. **向后兼容**: 现有代码无需修改即可继续使用

## 未来扩展

- 支持更多对象类型的特殊字段
- 添加评论的标签和分类功能
- 实现评论的推荐和排序算法
- 支持评论的富文本内容
- 添加评论的审核和举报功能

## 相关文档

- [通用对象评论API文档](../../../services/comment-service/docs/universal_object_comment_api.md)
- [数据库迁移记录](../../../docs/comment_service_database_migration_record.md)
- [评论服务README](../../../services/comment-service/README_UNIVERSAL_COMMENT.md)
