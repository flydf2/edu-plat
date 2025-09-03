# 教师分析页面API接口开发文档

## 概述

本文档描述了为教师课程分析页面(`src/views/teacher/Analytics.vue`)开发后端API接口的详细规划和实现方案。该接口将为教师提供完整的课程数据分析功能，包括统计数据、进度趋势、评分分布和学生活跃度排行等。

## 接口需求分析

### 1. 主要功能需求

- **统计概览**：展示教师课程的关键指标
- **趋势分析**：学生学习进度的时间趋势
- **分布分析**：课程评分的分布情况
- **排行榜**：学生活跃度和进度排名
- **时间筛选**：支持不同时间范围的数据查看

### 2. 用户角色

- **主要用户**：教师用户
- **权限要求**：需要JWT认证，只能查看自己的课程数据

## API接口设计

### 1. 教师课程分析数据接口

#### 接口基本信息
- **接口名称**: 获取教师课程分析数据
- **请求方法**: `GET`
- **接口路径**: `/api/v1/courses/teacher/analytics`
- **认证方式**: JWT Token (Bearer)
- **接口描述**: 获取指定教师的课程分析数据，包括统计数据、进度趋势、评分分布和学生活跃度

#### 请求参数

**Query Parameters**:
```typescript
interface AnalyticsRequest {
  timeRange: '7d' | '30d' | 'term'  // 时间范围：近7天、近30天、本学期
}
```

**参数说明**:
- `timeRange`: 时间范围选择
  - `7d`: 近7天
  - `30d`: 近30天  
  - `term`: 本学期

#### 响应数据结构

```typescript
interface AnalyticsResponse {
  code: number           // 响应状态码
  message: string        // 响应消息
  data: {
    stats: {
      totalStudents: number      // 总学生数
      studentChange: number      // 学生数量变化率(%)
      averageCompletionRate: number  // 平均完成率(%)
      completionChange: number   // 完成率变化率(%)
      averageRating: number      // 平均评分(1-5)
      ratingChange: number       // 评分变化率
      activityRate: number       // 活跃度(%)
      activityChange: number     // 活跃度变化率(%)
    }
    progressData: Array<{
      date: string              // 日期 (YYYY-MM-DD)
      completion: number        // 完成率(%)
    }>
    ratingData: Array<{
      name: string              // 评分等级名称
      value: number             // 学生数量
    }>
    studentActivity: Array<{
      rank: number              // 排名
      name: string              // 学生姓名
      id: string                // 学号
      progress: number          // 完成进度(%)
      activity: number          // 活跃度(%)
      lastActive: string        // 最后活跃时间(ISO 8601)
    }>
  }
}
```

#### 响应示例

**成功响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "stats": {
      "totalStudents": 156,
      "studentChange": 12.5,
      "averageCompletionRate": 78.3,
      "completionChange": 5.2,
      "averageRating": 4.6,
      "ratingChange": 0.3,
      "activityRate": 85.7,
      "activityChange": -2.1
    },
    "progressData": [
      {
        "date": "2024-01-01",
        "completion": 75.2
      },
      {
        "date": "2024-01-02", 
        "completion": 76.8
      }
    ],
    "ratingData": [
      {
        "name": "5星",
        "value": 45
      },
      {
        "name": "4星",
        "value": 38
      },
      {
        "name": "3星",
        "value": 12
      },
      {
        "name": "2星",
        "value": 3
      },
      {
        "name": "1星",
        "value": 2
      }
    ],
    "studentActivity": [
      {
        "rank": 1,
        "name": "张三",
        "id": "2024001",
        "progress": 95,
        "activity": 92,
        "lastActive": "2024-01-15T10:30:00Z"
      },
      {
        "rank": 2,
        "name": "李四",
        "id": "2024002", 
        "progress": 88,
        "activity": 89,
        "lastActive": "2024-01-15T09:15:00Z"
      }
    ]
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "Invalid time range parameter",
  "data": null
}
```

```json
{
  "code": 401,
  "message": "Unauthorized",
  "data": null
}
```

```json
{
  "code": 500,
  "message": "Internal server error",
  "data": null
}
```

## 技术实现方案

### 1. 项目结构

```
services/course-service/
├── internal/
│   ├── handler/
│   │   └── course_handler.go          # 添加新的handler方法
│   ├── service/
│   │   └── course_service.go          # 添加新的service方法
│   ├── repository/
│   │   └── course_repository.go       # 添加新的repository方法
│   ├── dto/
│   │   ├── request/
│   │   │   └── analytics_request.go   # 请求DTO
│   │   └── response/
│   │       └── analytics_response.go  # 响应DTO
│   └── model/
│       └── analytics.go               # 分析数据模型
└── pkg/
    └── utils/
        └── time_utils.go              # 时间处理工具
```

### 2. 代码实现

#### 2.1 DTO结构体定义

**请求DTO** (`internal/dto/request/analytics_request.go`):
```go
package request

import "github.com/gin-gonic/gin"

// TeacherAnalyticsRequest 教师分析数据请求
type TeacherAnalyticsRequest struct {
    TimeRange string `form:"timeRange" binding:"required,oneof=7d 30d term"`
}

// Validate 验证请求参数
func (r *TeacherAnalyticsRequest) Validate(c *gin.Context) error {
    if err := c.ShouldBindQuery(r); err != nil {
        return err
    }
    return nil
}
```

**响应DTO** (`internal/dto/response/analytics_response.go`):
```go
package response

// TeacherAnalyticsStats 教师分析统计数据
type TeacherAnalyticsStats struct {
    TotalStudents         int     `json:"totalStudents"`
    StudentChange         float64 `json:"studentChange"`
    AverageCompletionRate float64 `json:"averageCompletionRate"`
    CompletionChange      float64 `json:"completionChange"`
    AverageRating         float64 `json:"averageRating"`
    RatingChange          float64 `json:"ratingChange"`
    ActivityRate          float64 `json:"activityRate"`
    ActivityChange        float64 `json:"activityChange"`
}

// ProgressData 进度数据
type ProgressData struct {
    Date       string  `json:"date"`
    Completion float64 `json:"completion"`
}

// RatingData 评分数据
type RatingData struct {
    Name  string `json:"name"`
    Value int    `json:"value"`
}

// StudentActivity 学生活跃度
type StudentActivity struct {
    Rank       int     `json:"rank"`
    Name       string  `json:"name"`
    ID         string  `json:"id"`
    Progress   float64 `json:"progress"`
    Activity   float64 `json:"activity"`
    LastActive string  `json:"lastActive"`
}

// TeacherAnalyticsResponse 教师分析数据响应
type TeacherAnalyticsResponse struct {
    Stats           TeacherAnalyticsStats `json:"stats"`
    ProgressData    []ProgressData       `json:"progressData"`
    RatingData      []RatingData         `json:"ratingData"`
    StudentActivity []StudentActivity     `json:"studentActivity"`
}
```

#### 2.2 Service层实现

**Service接口** (`internal/service/course_service.go`):
```go
// CourseService 课程服务接口
type CourseService interface {
    // ... 其他方法
    
    // GetTeacherAnalytics 获取教师分析数据
    GetTeacherAnalytics(ctx context.Context, teacherID int64, timeRange string) (*response.TeacherAnalyticsResponse, error)
}
```

**Service实现** (`internal/service/course_service.go`):
```go
// GetTeacherAnalytics 获取教师分析数据
func (s *courseService) GetTeacherAnalytics(ctx context.Context, teacherID int64, timeRange string) (*response.TeacherAnalyticsResponse, error) {
    // 1. 获取统计数据
    stats, err := s.repo.GetTeacherAnalyticsStats(ctx, teacherID, timeRange)
    if err != nil {
        return nil, fmt.Errorf("failed to get teacher stats: %w", err)
    }
    
    // 2. 获取进度趋势数据
    progressData, err := s.repo.GetTeacherProgressTrend(ctx, teacherID, timeRange)
    if err != nil {
        return nil, fmt.Errorf("failed to get progress trend: %w", err)
    }
    
    // 3. 获取评分分布数据
    ratingData, err := s.repo.GetTeacherRatingDistribution(ctx, teacherID)
    if err != nil {
        return nil, fmt.Errorf("failed to get rating distribution: %w", err)
    }
    
    // 4. 获取学生活跃度排行
    studentActivity, err := s.repo.GetTeacherStudentActivityRank(ctx, teacherID)
    if err != nil {
        return nil, fmt.Errorf("failed to get student activity rank: %w", err)
    }
    
    return &response.TeacherAnalyticsResponse{
        Stats:           *stats,
        ProgressData:    progressData,
        RatingData:      ratingData,
        StudentActivity: studentActivity,
    }, nil
}
```

#### 2.3 Repository层实现

**Repository接口** (`internal/repository/course_repository.go`):
```go
// CourseRepository 课程数据访问接口
type CourseRepository interface {
    // ... 其他方法
    
    // GetTeacherAnalyticsStats 获取教师分析统计数据
    GetTeacherAnalyticsStats(ctx context.Context, teacherID int64, timeRange string) (*response.TeacherAnalyticsStats, error)
    
    // GetTeacherProgressTrend 获取教师进度趋势
    GetTeacherProgressTrend(ctx context.Context, teacherID int64, timeRange string) ([]response.ProgressData, error)
    
    // GetTeacherRatingDistribution 获取教师评分分布
    GetTeacherRatingDistribution(ctx context.Context, teacherID int64) ([]response.RatingData, error)
    
    // GetTeacherStudentActivityRank 获取教师学生活跃度排行
    GetTeacherStudentActivityRank(ctx context.Context, teacherID int64) ([]response.StudentActivity, error)
}
```

**Repository实现** (`internal/repository/course_repository.go`):
```go
// GetTeacherAnalyticsStats 获取教师分析统计数据
func (r *courseRepository) GetTeacherAnalyticsStats(ctx context.Context, teacherID int64, timeRange string) (*response.TeacherAnalyticsStats, error) {
    // 1. 获取当前统计数据
    currentStats, err := r.getCurrentTeacherStats(ctx, teacherID)
    if err != nil {
        return nil, err
    }
    
    // 2. 获取对比统计数据（上周或上月）
    comparisonStats, err := r.getComparisonTeacherStats(ctx, teacherID, timeRange)
    if err != nil {
        return nil, err
    }
    
    // 3. 计算变化率
    stats := &response.TeacherAnalyticsStats{
        TotalStudents:         currentStats.TotalStudents,
        StudentChange:         r.calculateChangeRate(currentStats.TotalStudents, comparisonStats.TotalStudents),
        AverageCompletionRate: currentStats.AverageCompletionRate,
        CompletionChange:      r.calculateChangeRate(currentStats.AverageCompletionRate, comparisonStats.AverageCompletionRate),
        AverageRating:         currentStats.AverageRating,
        RatingChange:          r.calculateChangeRate(currentStats.AverageRating, comparisonStats.AverageRating),
        ActivityRate:          currentStats.ActivityRate,
        ActivityChange:        r.calculateChangeRate(currentStats.ActivityRate, comparisonStats.ActivityRate),
    }
    
    return stats, nil
}

// GetTeacherProgressTrend 获取教师进度趋势
func (r *courseRepository) GetTeacherProgressTrend(ctx context.Context, teacherID int64, timeRange string) ([]response.ProgressData, error) {
    query := `
        SELECT 
            DATE(ce.updated_at) as date,
            AVG(ce.progress) as completion
        FROM course_enrollments ce
        JOIN courses c ON ce.course_id = c.id
        WHERE c.teacher_id = ? 
          AND ce.status = 'enrolled'
          AND ce.updated_at >= ?
        GROUP BY DATE(ce.updated_at)
        ORDER BY date
    `
    
    // 根据时间范围计算起始日期
    startDate := r.calculateStartDate(timeRange)
    
    rows, err := r.db.QueryContext(ctx, query, teacherID, startDate)
    if err != nil {
        return nil, fmt.Errorf("failed to query progress trend: %w", err)
    }
    defer rows.Close()
    
    var progressData []response.ProgressData
    for rows.Next() {
        var data response.ProgressData
        if err := rows.Scan(&data.Date, &data.Completion); err != nil {
            return nil, fmt.Errorf("failed to scan progress data: %w", err)
        }
        progressData = append(progressData, data)
    }
    
    return progressData, nil
}

// GetTeacherRatingDistribution 获取教师评分分布
func (r *courseRepository) GetTeacherRatingDistribution(ctx context.Context, teacherID int64) ([]response.RatingData, error) {
    query := `
        SELECT 
            CASE 
                WHEN r.rating = 5 THEN '5星'
                WHEN r.rating = 4 THEN '4星'
                WHEN r.rating = 3 THEN '3星'
                WHEN r.rating = 2 THEN '2星'
                WHEN r.rating = 1 THEN '1星'
            END as name,
            COUNT(*) as value
        FROM course_reviews r
        JOIN courses c ON r.course_id = c.id
        WHERE c.teacher_id = ?
        GROUP BY r.rating
        ORDER BY r.rating DESC
    `
    
    rows, err := r.db.QueryContext(ctx, query, teacherID)
    if err != nil {
        return nil, fmt.Errorf("failed to query rating distribution: %w", err)
    }
    defer rows.Close()
    
    var ratingData []response.RatingData
    for rows.Next() {
        var data response.RatingData
        if err := rows.Scan(&data.Name, &data.Value); err != nil {
            return nil, fmt.Errorf("failed to scan rating data: %w", err)
        }
        ratingData = append(ratingData, data)
    }
    
    return ratingData, nil
}

// GetTeacherStudentActivityRank 获取教师学生活跃度排行
func (r *courseRepository) GetTeacherStudentActivityRank(ctx context.Context, teacherID int64) ([]response.StudentActivity, error) {
    query := `
        SELECT 
            ROW_NUMBER() OVER (ORDER BY ce.activity_score DESC, ce.progress DESC) as rank,
            s.name,
            s.student_id,
            ce.progress,
            ce.activity_score,
            ce.last_active_at
        FROM course_enrollments ce
        JOIN courses c ON ce.course_id = c.id
        JOIN students s ON ce.student_id = s.id
        WHERE c.teacher_id = ? AND ce.status = 'enrolled'
        ORDER BY ce.activity_score DESC, ce.progress DESC
        LIMIT 20
    `
    
    rows, err := r.db.QueryContext(ctx, query, teacherID)
    if err != nil {
        return nil, fmt.Errorf("failed to query student activity rank: %w", err)
    }
    defer rows.Close()
    
    var studentActivity []response.StudentActivity
    for rows.Next() {
        var data response.StudentActivity
        var lastActive sql.NullTime
        if err := rows.Scan(&data.Rank, &data.Name, &data.ID, &data.Progress, &data.Activity, &lastActive); err != nil {
            return nil, fmt.Errorf("failed to scan student activity data: %w", err)
        }
        
        if lastActive.Valid {
            data.LastActive = lastActive.Time.Format(time.RFC3339)
        } else {
            data.LastActive = ""
        }
        
        studentActivity = append(studentActivity, data)
    }
    
    return studentActivity, nil
}
```

#### 2.4 Handler层实现

**Handler方法** (`internal/handler/course_handler.go`):
```go
// GetTeacherAnalytics 获取教师分析数据
func (h *CourseHandler) GetTeacherAnalytics(c *gin.Context) {
    log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())
    
    // 1. 验证请求参数
    var req request.TeacherAnalyticsRequest
    if err := req.Validate(c); err != nil {
        log.Error("Invalid analytics request parameters", zap.Error(err))
        c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
            http.StatusBadRequest,
            "Invalid request parameters",
            map[string]interface{}{"error": err.Error()},
        ))
        return
    }
    
    // 2. 获取当前用户ID（教师ID）
    teacherID, err := utils.GetUserIDFromContext(c)
    if err != nil {
        log.Error("Failed to get user ID from context", zap.Error(err))
        c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
            http.StatusUnauthorized,
            "Unauthorized",
            nil,
        ))
        return
    }
    
    // 3. 调用服务层获取分析数据
    analyticsData, err := h.service.GetTeacherAnalytics(c.Request.Context(), teacherID, req.TimeRange)
    if err != nil {
        log.Error("Failed to get teacher analytics data", zap.Error(err))
        c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
            http.StatusInternalServerError,
            "Failed to get analytics data",
            map[string]interface{}{"error": err.Error()},
        ))
        return
    }
    
    // 4. 返回成功响应
    c.JSON(http.StatusOK, response.NewStandardSuccessResponse(analyticsData))
}
```

#### 2.5 路由注册

在`RegisterRoutes`方法中添加新路由：
```go
func (h *CourseHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
    // ... 现有路由
    
    // 受保护路由
    protected := router.Group("/courses")
    protected.Use(authMiddleware.JWTAuth())
    {
        // ... 现有受保护路由
        
        // 教师分析数据路由
        protected.GET("/teacher/analytics", h.GetTeacherAnalytics)
    }
}
```

### 3. 工具函数

**时间工具** (`pkg/utils/time_utils.go`):
```go
package utils

import "time"

// CalculateStartDate 根据时间范围计算起始日期
func CalculateStartDate(timeRange string) time.Time {
    now := time.Now()
    
    switch timeRange {
    case "7d":
        return now.AddDate(0, 0, -7)
    case "30d":
        return now.AddDate(0, 0, -30)
    case "term":
        // 假设学期从9月开始，到次年6月结束
        if now.Month() >= 9 {
            return time.Date(now.Year(), 9, 1, 0, 0, 0, 0, now.Location())
        } else {
            return time.Date(now.Year()-1, 9, 1, 0, 0, 0, 0, now.Location())
        }
    default:
        return now.AddDate(0, 0, -7) // 默认7天
    }
}

// CalculateChangeRate 计算变化率
func CalculateChangeRate(current, previous float64) float64 {
    if previous == 0 {
        if current == 0 {
            return 0
        }
        return 100
    }
    return ((current - previous) / previous) * 100
}
```

## 数据库设计

### 1. 相关数据表

#### 1.1 课程表 (courses)
```sql
CREATE TABLE courses (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    teacher_id BIGINT NOT NULL,
    status ENUM('draft', 'published', 'unpublished') DEFAULT 'draft',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_teacher_id (teacher_id),
    INDEX idx_status (status)
);
```

#### 1.2 课程报名表 (course_enrollments)
```sql
CREATE TABLE course_enrollments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    course_id BIGINT NOT NULL,
    student_id BIGINT NOT NULL,
    status ENUM('enrolled', 'completed', 'dropped') DEFAULT 'enrolled',
    progress DECIMAL(5,2) DEFAULT 0.00, -- 完成进度百分比
    activity_score DECIMAL(5,2) DEFAULT 0.00, -- 活跃度分数
    last_active_at TIMESTAMP NULL, -- 最后活跃时间
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_course_id (course_id),
    INDEX idx_student_id (student_id),
    INDEX idx_status (status),
    INDEX idx_progress (progress),
    INDEX idx_activity_score (activity_score)
);
```

#### 1.3 课程评价表 (course_reviews)
```sql
CREATE TABLE course_reviews (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    course_id BIGINT NOT NULL,
    student_id BIGINT NOT NULL,
    rating TINYINT NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_course_id (course_id),
    INDEX idx_rating (rating)
);
```

#### 1.4 学生表 (students)
```sql
CREATE TABLE students (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    student_id VARCHAR(50) UNIQUE NOT NULL, -- 学号
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_student_id (student_id)
);
```

### 2. 索引优化

为了提高查询性能，建议添加以下复合索引：
```sql
-- 课程报名表复合索引
ALTER TABLE course_enrollments ADD INDEX idx_teacher_progress (teacher_id, progress);
ALTER TABLE course_enrollments ADD INDEX idx_teacher_activity (teacher_id, activity_score);
ALTER TABLE course_enrollments ADD INDEX idx_teacher_updated (teacher_id, updated_at);

-- 课程评价表复合索引
ALTER TABLE course_reviews ADD INDEX idx_teacher_rating (teacher_id, rating);
```

## 性能优化策略

### 1. 数据库查询优化

- **分页查询**：学生活跃度排行限制返回数量
- **索引优化**：合理使用复合索引提高查询效率
- **查询缓存**：对不经常变化的数据使用Redis缓存

### 2. 应用层优化

- **并发处理**：使用goroutine并发获取不同类型的数据
- **数据聚合**：在数据库层面进行数据聚合，减少应用层计算
- **连接池**：合理配置数据库连接池参数

### 3. 缓存策略

```go
// 缓存键设计
const (
    TeacherStatsCacheKey     = "teacher:stats:%d:%s"      // teacher:stats:{teacherID}:{timeRange}
    TeacherProgressCacheKey  = "teacher:progress:%d:%s"   // teacher:progress:{teacherID}:{timeRange}
    TeacherRatingCacheKey    = "teacher:rating:%d"        // teacher:rating:{teacherID}
    TeacherActivityCacheKey  = "teacher:activity:%d"      // teacher:activity:{teacherID}
)

// 缓存过期时间
const (
    StatsCacheExpiration     = 5 * time.Minute    // 统计数据缓存5分钟
    ProgressCacheExpiration  = 10 * time.Minute   // 进度数据缓存10分钟
    RatingCacheExpiration    = 30 * time.Minute   // 评分数据缓存30分钟
    ActivityCacheExpiration  = 15 * time.Minute   // 活跃度数据缓存15分钟
)
```

## 测试方案

### 1. 单元测试

#### 1.1 Service层测试
```go
func TestCourseService_GetTeacherAnalytics(t *testing.T) {
    // 测试用例
    tests := []struct {
        name      string
        teacherID int64
        timeRange string
        wantErr   bool
    }{
        {"valid request", 1, "7d", false},
        {"invalid time range", 1, "invalid", true},
        {"teacher not found", 999, "7d", true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // 测试实现
        })
    }
}
```

#### 1.2 Repository层测试
```go
func TestCourseRepository_GetTeacherAnalyticsStats(t *testing.T) {
    // 测试数据库查询逻辑
}
```

### 2. 集成测试

#### 2.1 API接口测试
```bash
# 测试获取教师分析数据
curl -X GET "http://localhost:8084/api/v1/courses/teacher/analytics?timeRange=7d" \
  -H "Authorization: Bearer {JWT_TOKEN}"
```

#### 2.2 性能测试
```bash
# 使用ab进行压力测试
ab -n 1000 -c 10 -H "Authorization: Bearer {JWT_TOKEN}" \
  "http://localhost:8084/api/v1/courses/teacher/analytics?timeRange=7d"
```

### 3. 测试数据准备

```sql
-- 插入测试数据
INSERT INTO courses (title, teacher_id, status) VALUES 
('测试课程1', 1, 'published'),
('测试课程2', 1, 'published');

INSERT INTO course_enrollments (course_id, student_id, status, progress, activity_score) VALUES 
(1, 1, 'enrolled', 85.5, 78.2),
(1, 2, 'enrolled', 92.3, 89.1);

INSERT INTO course_reviews (course_id, student_id, rating) VALUES 
(1, 1, 5),
(1, 2, 4);
```

## 部署和监控

### 1. 部署配置

#### 1.1 Docker配置
```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o course-service ./cmd/course-service

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/course-service .
EXPOSE 8084
CMD ["./course-service"]
```

#### 1.2 环境变量配置
```bash
# .env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=NkKMRtRPdBrCrAii
DB_NAME=edu_plat
REDIS_HOST=localhost
REDIS_PORT=6379
JWT_SECRET=your-secret-key
```

### 2. 监控指标

#### 2.1 业务指标
- API调用次数和成功率
- 响应时间分布
- 数据查询性能

#### 2.2 系统指标
- CPU和内存使用率
- 数据库连接池状态
- Redis缓存命中率

### 3. 日志记录

```go
// 结构化日志记录
log.Info("Teacher analytics data retrieved",
    zap.Int64("teacher_id", teacherID),
    zap.String("time_range", timeRange),
    zap.Duration("duration", time.Since(start)),
    zap.Int("students_count", len(analyticsData.StudentActivity)),
)
```

## 安全考虑

### 1. 认证和授权

- **JWT验证**：确保只有认证用户才能访问
- **权限检查**：验证用户只能查看自己的数据
- **参数验证**：严格验证输入参数，防止SQL注入

### 2. 数据安全

- **敏感信息过滤**：不返回学生敏感信息
- **访问日志**：记录所有API访问日志
- **速率限制**：防止API滥用

### 3. 输入验证

```go
// 时间范围验证
func validateTimeRange(timeRange string) bool {
    validRanges := map[string]bool{
        "7d":   true,
        "30d":  true,
        "term": true,
    }
    return validRanges[timeRange]
}
```

## 后续扩展

### 1. 功能扩展

- **数据导出**：支持Excel/PDF格式导出
- **更多时间范围**：支持自定义时间范围
- **数据对比**：支持不同时期数据对比
- **实时更新**：WebSocket实时数据推送

### 2. 性能优化

- **数据分片**：大数据量时分片处理
- **异步计算**：后台异步计算复杂统计数据
- **CDN加速**：静态资源CDN分发

### 3. 用户体验

- **数据缓存**：前端数据缓存减少请求
- **离线支持**：PWA离线访问支持
- **移动端优化**：响应式设计和触摸优化

## 总结

本文档详细描述了教师分析页面API接口的开发方案，包括：

1. **完整的接口设计**：请求参数、响应结构、错误处理
2. **详细的技术实现**：分层架构、代码示例、数据库设计
3. **性能优化策略**：缓存策略、索引优化、并发处理
4. **全面的测试方案**：单元测试、集成测试、性能测试
5. **部署和监控**：Docker配置、监控指标、日志记录
6. **安全考虑**：认证授权、数据安全、输入验证

该API接口将为教师提供完整的课程数据分析功能，帮助他们更好地了解学生学习情况和课程效果，为教学决策提供数据支持。通过合理的架构设计和优化策略，确保接口的性能、安全性和可维护性。
