# 学生学习统计接口开发文档

## 功能概述
开发了`/api/v1/students/${studentId}/learning-stats`接口，用于获取学生的学习统计信息，包括报课数量、学习时长、已完成课程数量和待完成作业数量。

## 修改文件列表
1. `/services/course-service/internal/handler/course_handler.go`
2. `/services/course-service/internal/service/course_service.go`
3. `/services/course-service/internal/repository/course_repository.go`
4. `/docs/course-service-get-learning-stats.md` (本文件)

## 详细修改内容

### 1. 路由注册与Handler实现
在`course_handler.go`中：
- 注册了受保护路由`/students/:student_id/learning-stats`
- 实现了`GetLearningStats`方法，负责解析学生ID参数，调用服务层方法，并返回响应

```go
// 路由注册
protected.GET("/students/:student_id/learning-stats", h.GetLearningStats)

// 方法实现
alidator := validation.DefaultValidator
studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
if err != nil {
    response.Fail(c, http.StatusBadRequest, "无效的学生ID")
    return
}

stats, err := h.service.GetLearningStats(c.Request.Context(), studentID)
if err != nil {
    response.Fail(c, http.StatusInternalServerError, "获取学习统计失败")
    return
}

response.Success(c, http.StatusOK, "获取学习统计成功", stats)
```

### 2. Service层接口定义与实现
在`course_service.go`中：
- 在`CourseService`接口中添加了`GetLearningStats`方法定义
- 实现了`GetLearningStats`方法，调用repository层获取数据

```go
// 接口定义
GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error)

// 方法实现
func (s *courseService) GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error) {
    return s.repo.GetLearningStats(ctx, studentID)
}
```

### 3. Repository层接口定义与实现
在`course_repository.go`中：
- 在`CourseRepository`接口中添加了`GetLearningStats`方法定义
- 实现了`GetLearningStats`方法，查询学生的学习统计数据

```go
// 接口定义
GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error)

// 方法实现
func (r *courseRepository) GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error) {
    stats := make(map[string]interface{})

    // 查询报名课程数量
    var enrolledCourses int64
    enrolledQuery := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ?", studentID)
    if err := enrolledQuery.Count(&enrolledCourses).Error; err != nil {
        return nil, err
    }
    stats["enrolled_courses"] = enrolledCourses

    // 查询已完成课程数量
    var completedCourses int64
    completedQuery := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ? AND status = ?", studentID, "completed")
    if err := completedQuery.Count(&completedCourses).Error; err != nil {
        return nil, err
    }
    stats["completed_courses"] = completedCourses

    // 查询学习时长
    var learningHours float64
    learningQuery := r.db.WithContext(ctx).Table("learning_records").Select("SUM(duration) as total_duration").Where("user_id = ?", studentID)
    if err := learningQuery.Scan(&learningHours).Error; err != nil {
        learningHours = 0
    }
    stats["learning_hours"] = learningHours

    // 查询待完成作业数量
    var pendingAssignments int64
    assignmentQuery := r.db.WithContext(ctx).Table("assignments").Where("student_id = ? AND status = ?", studentID, "pending")
    if err := assignmentQuery.Count(&pendingAssignments).Error; err != nil {
        pendingAssignments = 0
    }
    stats["pending_assignments"] = pendingAssignments

    return stats, nil
}
```

## 使用方法
### 请求URL
`GET /api/v1/students/${studentId}/learning-stats`

### 请求参数
- `studentId` (路径参数): 学生ID

### 响应示例
```json
{
    "code": 200,
    "message": "获取学习统计成功",
    "data": {
        "enrolled_courses": 5,
        "learning_hours": 42.5,
        "completed_courses": 2,
        "pending_assignments": 3
    }
}
```

## 注意事项
1. 接口需要身份验证
2. 学习时长和待完成作业数量的查询依赖于`learning_records`和`assignments`表，如果这些表不存在，相关字段将返回0
3. 学生ID必须是有效的数字