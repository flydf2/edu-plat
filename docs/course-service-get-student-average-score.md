# 学生平均成绩接口开发文档

## 功能概述
开发了`/api/v1/students/${studentId}/average-score`接口，用于获取学生的平均成绩。

## 修改文件列表
1. `/services/course-service/internal/handler/course_handler.go`
2. `/services/course-service/internal/service/course_service.go`
3. `/services/course-service/internal/repository/course_repository.go`
4. `/docs/course-service-get-student-average-score.md` (本文件)

## 详细修改内容

### 1. 路由注册与Handler实现
在`course_handler.go`中：
- 注册了受保护路由`/students/:student_id/average-score`
- 实现了`GetStudentAverageScore`方法，负责解析学生ID参数，调用服务层方法，并返回响应

```go
// 路由注册
protected.GET("/students/:student_id/average-score", h.GetStudentAverageScore)

// 方法实现
func (h *CourseHandler) GetStudentAverageScore(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取学生ID
	studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
	if err != nil {
		log.Error("Invalid student ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid student ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 调用服务层获取平均成绩
	averageScore, err := h.service.GetStudentAverageScore(c.Request.Context(), studentID)
	if err != nil {
		log.Error("Failed to get student average score", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get student average score",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"average_score": averageScore,
	}))
}
```

### 2. Service层接口定义与实现
在`course_service.go`中：
- 在`CourseService`接口中添加了`GetStudentAverageScore`方法定义
- 实现了`GetStudentAverageScore`方法，调用repository层获取数据

```go
// 接口定义
GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error)

// 方法实现
func (s *courseService) GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error) {
	return s.repo.GetStudentAverageScore(ctx, studentID)
}
```

### 3. Repository层接口定义与实现
在`course_repository.go`中：
- 在`CourseRepository`接口中添加了`GetStudentAverageScore`方法定义
- 实现了`GetStudentAverageScore`方法，查询学生的平均成绩

```go
// 接口定义
GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error)

// 方法实现
func (r *courseRepository) GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error) {
	var averageScore float64

	// 假设存在score_records表，存储学生的成绩记录
	// 查询学生的平均成绩
	query := r.db.WithContext(ctx).Table("score_records").
		Select("AVG(score) as average_score").
		Where("student_id = ?", studentID)

	// 执行查询并扫描结果
	if err := query.Scan(&averageScore).Error; err != nil {
		// 如果表不存在或查询失败，返回0和错误
		return 0, err
	}

	return averageScore, nil
}
```

## 使用方法
### 请求URL
`GET /api/v1/students/${studentId}/average-score`

### 请求参数
- `studentId` (路径参数): 学生ID

### 响应示例
```json
{
    "code": 200,
    "message": "获取学生平均成绩成功",
    "data": {
        "average_score": 85.5
    }
}
```

## 注意事项
1. 接口需要身份验证
2. 平均成绩的查询依赖于`score_records`表，如果该表不存在或没有相关数据，将返回错误
3. 学生ID必须是有效的数字