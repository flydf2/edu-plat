# Comment Service 路由注册文档

## 路由结构

### 基础路径
- 健康检查: `/health`, `/api/v1/courses/health`
- 评论接口: `/api/v1/comments`

### 路由分组

#### 1. 公开路由组 (无需认证)
路径前缀: `/comments`

| 路由 | 方法 | 描述 | 处理器 |
|------|------|------|--------|
| `/course/:course_id` | GET | 获取课程评论列表 | GetCommentsByCourseID |
| `/course-with-replies/:course_id` | GET | 获取带回复的课程评论 | GetCommentsWithRepliesByCourseID |
| `/:id` | GET | 获取单个评论详情 | GetCommentByID |
| `/:id/replies` | GET | 获取评论的回复列表 | GetRepliesByCommentID |
| `/rating/:course_id` | GET | 获取课程评分统计 | GetCourseRating |

#### 2. 受保护路由组 (需要JWT认证)
路径前缀: `/comments`
中间件: `authMiddleware.JWTAuth()`

| 路由 | 方法 | 描述 | 处理器 |
|------|------|------|--------|
| `/` | POST | 创建新评论 | CreateComment |
| `/replies` | POST | 创建回复 | CreateReply |
| `/:id` | PUT | 更新评论 | UpdateComment |
| `/:id` | DELETE | 删除评论 | DeleteComment |
| `/user` | GET | 获取用户评论列表 | GetCommentsByUserID |

### 路由注册代码

#### 健康检查路由注册
```go
func (h *HealthHandler) RegisterRoutes(router *gin.RouterGroup) {
    // 公开的健康检查端点
    router.GET("/health", h.HealthCheck)
    router.GET("/api/v1/courses/health", h.HealthCheck)
}
```

#### 评论路由注册
```go
func (h *CommentHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
    // 公开路由
    comments := router.Group("/comments")
    {
        comments.GET("/course/:course_id", h.GetCommentsByCourseID)
        comments.GET("/course-with-replies/:course_id", h.GetCommentsWithRepliesByCourseID)
        comments.GET("/:id", h.GetCommentByID)
        comments.GET("/:id/replies", h.GetRepliesByCommentID)
        comments.GET("/rating/:course_id", h.GetCourseRating)
    }

    // 受保护路由
    protected := router.Group("/comments")
    protected.Use(authMiddleware.JWTAuth())
    {
        protected.POST("", h.CreateComment)
        protected.POST("/replies", h.CreateReply)
        protected.PUT("/:id", h.UpdateComment)
        protected.DELETE("/:id", h.DeleteComment)
        protected.GET("/user", h.GetCommentsByUserID)
    }
}
```

### 路由使用示例

#### 在main.go中的注册
```go
// 注册路由
commentHandler := handler.NewCommentHandler(commentService)
healthHandler := handler.NewHealthHandler()

// 注册路由组
v1 := router.Group("/api/v1")
{
    commentHandler.RegisterRoutes(v1, authMiddleware)
    healthHandler.RegisterRoutes(v1)
}
```

### 参数说明

#### 路径参数
- `:course_id` - 课程ID (int64)
- `:id` - 评论ID (int64)

#### 查询参数
- `page` - 页码，默认1 (int)
- `pageSize` - 每页数量，默认10 (int)

#### 认证头
- `Authorization: Bearer <jwt_token>` - 用于受保护路由

### 中间件配置

#### 认证中间件
- 中间件: `middleware.AuthMiddleware.JWTAuth()`
- 作用: 验证JWT token并设置用户上下文
- 应用范围: 所有受保护的路由

#### CORS中间件
- 全局应用
- 允许跨域请求

#### 日志中间件
- 全局应用
- 记录请求日志

### 错误处理

#### 路由级错误
- 404: 路由不存在
- 405: 方法不允许
- 500: 内部服务器错误

#### 业务级错误
- 400: 参数验证失败
- 401: 未授权访问
- 403: 权限不足
- 404: 资源不存在