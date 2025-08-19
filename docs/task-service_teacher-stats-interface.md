# 教师接单统计接口开发文档

## 概述
本文档记录了教师接单统计接口的开发过程和实现细节。该接口用于获取教师的任务统计数据，包括可用任务、已申请任务、进行中任务和已完成任务的数量。

## 接口信息

- **接口路径**：`/api/v1/tasks/teacher/stats`
- **请求方法**：GET
- **认证要求**：需要JWT认证

## 数据结构定义

### 请求参数 (TeacherTaskStatsRequest)
```go
// TeacherTaskStatsRequest 教师任务统计请求参数
type TeacherTaskStatsRequest struct {
	// 任务类型
	TaskType string `form:"task_type" binding:"omitempty"`
	// 学科
	Subject string `form:"subject" binding:"omitempty"`
	// 年级
	Grade string `form:"grade" binding:"omitempty"`
	// 价格最低
	PriceMin float64 `form:"price_min" binding:"omitempty,numeric,gte=0"`
	// 价格最高
	PriceMax float64 `form:"price_max" binding:"omitempty,numeric,gtefield=PriceMin"`
	// 位置
	Location string `form:"location" binding:"omitempty"`
	// 状态
	Status string `form:"status" binding:"omitempty"`
}
```

### 响应结构 (TeacherTaskStats)
```go
// TeacherTaskStats 教师任务统计响应结构
type TeacherTaskStats struct {
	// 可用任务数量
	AvailableTasks int64 `json:"availableTasks"`
	// 已申请任务数量
	AppliedTasks int64 `json:"appliedTasks"`
	// 进行中任务数量
	InProgressTasks int64 `json:"inProgressTasks"`
	// 已完成任务数量
	CompletedTasks int64 `json:"completedTasks"`
}
```

## 实现细节

### 1. 仓库层实现
在`task_repository.go`中实现了`GetTeacherTaskStats`方法，负责查询和统计教师的任务数据：

```go
// GetTeacherTaskStats 获取教师任务统计
func (r *taskRepository) GetTeacherTaskStats(ctx context.Context, userID uint, req *dto.TeacherTaskStatsRequest) (*dto.TeacherTaskStats, error) {
	var stats dto.TeacherTaskStats

	// 查询可用任务（活跃且未被申请的任务）
	availableQuery := r.db.WithContext(ctx).Model(&model.Task{}).
		Where("status = ?", "active").
		Not("user_id = ?", userID).
		Joins("LEFT JOIN task_service_applications ON tasks.id = task_service_applications.task_id AND task_service_applications.applicant_id = ?", userID).
		Where("task_service_applications.id IS NULL")

	// 查询已申请任务
	appliedQuery := r.db.WithContext(ctx).Model(&model.Application{}).
		Where("applicant_id = ?", userID).
		Joins("JOIN task_service_tasks ON applications.task_id = task_service_tasks.id").
		Where("task_service_applications.status IN (?, ?)", "pending", "accepted")

	// 查询进行中任务（已接受的申请对应的任务）
	inProgressQuery := r.db.WithContext(ctx).Model(&model.Transaction{}).
		Where("teacher_id = ?", userID).
		Where("status = ?", "confirmed")

	// 查询已完成任务
	completedQuery := r.db.WithContext(ctx).Model(&model.Transaction{}).
		Where("teacher_id = ?", userID).
		Where("status = ?", "completed")

	// 应用筛选条件
	r.applyTeacherStatsFilters(availableQuery, req)
	r.applyTeacherStatsFilters(appliedQuery.Joins("JOIN task_service_tasks ON applications.task_id = task_service_tasks.id"), req)
	r.applyTeacherStatsFilters(inProgressQuery.Joins("JOIN task_service_tasks ON transactions.task_id = task_service_tasks.id"), req)
	r.applyTeacherStatsFilters(completedQuery.Joins("JOIN task_service_tasks ON transactions.task_id = task_service_tasks.id"), req)

	// 统计数量
	if err := availableQuery.Count(&stats.AvailableTasks).Error; err != nil {
		return nil, err
	}

	if err := appliedQuery.Count(&stats.AppliedTasks).Error; err != nil {
		return nil, err
	}

	if err := inProgressQuery.Count(&stats.InProgressTasks).Error; err != nil {
		return nil, err
	}

	if err := completedQuery.Count(&stats.CompletedTasks).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}
```

### 2. 服务层实现
在`task_service.go`中添加了`GetTeacherTaskStats`方法的接口定义和实现：

```go
// TaskService 任务服务接口
type TaskService interface {
	// 其他方法...
	GetTeacherTaskStats(ctx context.Context, userID uint, req *dto.TeacherTaskStatsRequest) (*dto.TeacherTaskStats, error)
}

// GetTeacherTaskStats 获取教师任务统计
func (s *taskService) GetTeacherTaskStats(ctx context.Context, userID uint, req *dto.TeacherTaskStatsRequest) (*dto.TeacherTaskStats, error) {
	return s.taskRepo.GetTeacherTaskStats(ctx, userID, req)
}
```

### 3. 处理器层实现
在`task_handler.go`中添加了`GetTeacherTaskStats`方法，处理HTTP请求和响应：

```go
// GetTeacherTaskStats 获取教师接单统计数据
// @Summary 获取教师接单统计数据
// @Description 获取教师的任务统计数据，包括可用任务、已申请任务、进行中任务和已完成任务
// @Tags 教师任务管理
// @Accept json
// @Produce json
// @Param task_type query string false "任务类型"
// @Param subject query string false "学科"
// @Param grade query string false "年级"
// @Param price_min query number false "价格最低"
// @Param price_max query number false "价格最高"
// @Param location query string false "位置"
// @Param status query string false "状态"
// @Success 200 {object} response.JSON{data=dto.TeacherTaskStats}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/teacher/stats [get]
func (h *TaskHandler) GetTeacherTaskStats(c *gin.Context) {
	// 获取用户ID
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	// 解析查询参数
	taskType := c.Query("task_type")
	subject := c.Query("subject")
	grade := c.Query("grade")
	location := c.Query("location")
	status := c.Query("status")

	// 解析价格参数
	priceMin, _ := strconv.ParseFloat(c.Query("price_min"), 64)
	priceMax, _ := strconv.ParseFloat(c.Query("price_max"), 64)

	// 构建请求参数
	req := &dto.TeacherTaskStatsRequest{
		TaskType: taskType,
		Subject:  subject,
		Grade:    grade,
		PriceMin: priceMin,
		PriceMax: priceMax,
		Location: location,
		Status:   status,
	}

	// 调用服务层方法
	stats, err := h.taskService.GetTeacherTaskStats(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取统计数据失败",
			"error":   err.Error(),
		})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取统计数据成功",
		"data":    stats,
	})
}
```

### 4. 路由配置
在`task_routes.go`中添加了教师接单统计接口的路由配置：

```go
// 需要认证的路由
	tasks.Use(authMiddleware.JWTAuth())
	{
		// 其他路由...
		
		// 教师任务统计
		teacher := tasks.Group("/teacher")
		{
			teacher.GET("/stats", h.GetTeacherTaskStats)
		}
	}
```

## 使用示例

### 接口调用示例
```javascript
getTeacherTaskStats: (params: {
  task_type?: TaskType
  subject?: string
  grade?: string
  price_min?: number
  price_max?: number
  location?: string
  status?: TaskStatus
}) => {
  return request<TeacherTaskStats>({
    url: '/api/v1/tasks/teacher/stats',
    method: 'get',
    params
  })
}
```

### 响应示例
```json
{
  "code": 200,
  "message": "获取统计数据成功",
  "data": {
    "availableTasks": 42,
    "appliedTasks": 8,
    "inProgressTasks": 3,
    "completedTasks": 15
  }
}
```

## 总结
教师接单统计接口已完成开发，实现了以下功能：
1. 支持多种筛选参数（任务类型、学科、年级、价格范围、位置、状态）
2. 返回教师相关的四类任务统计数据（可用任务、已申请任务、进行中任务、已完成任务）
3. 集成了JWT认证机制，确保只有授权用户可以访问
4. 提供了完整的错误处理和响应格式

接口路径为`/api/v1/tasks/teacher/stats`，遵循了项目现有的API设计规范和目录结构。