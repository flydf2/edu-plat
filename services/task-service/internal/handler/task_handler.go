package handler

import (
	"net/http"
	"strconv"

	"github.com/flydf2/edu-plat/services/task-service/internal/dto"
	"github.com/flydf2/edu-plat/services/task-service/internal/service"
	"github.com/flydf2/edu-plat/services/task-service/pkg/utils"

	"github.com/gin-gonic/gin"
)

// TaskHandler 任务处理器
type TaskHandler struct {
	taskService service.TaskService
}

// NewTaskHandler 创建任务处理器
func NewTaskHandler(taskService service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// CreateTask 创建任务
// @Summary 创建任务
// @Description 创建一个新的家教任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param task body dto.CreateTaskRequest true "任务信息"
// @Success 200 {object} response.JSON{data=dto.TaskResponse}
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 获取用户ID（从上下文中）
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	task, err := h.taskService.CreateTask(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务创建成功",
		"data":    task,
	})
}

// GetTask 获取任务详情
// @Summary 获取任务详情
// @Description 根据ID获取任务详情
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Success 200 {object} response.JSON{data=dto.TaskResponse}
// @Failure 404 {object} response.JSON
// @Router /api/v1/tasks/{id} [get]
func (h *TaskHandler) GetTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	task, err := h.taskService.GetTask(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "任务不存在",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    task,
	})
}

// GetTaskList 获取任务列表
// @Summary 获取任务列表
// @Description 获取任务列表，支持分页和筛选
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param task_type query string false "任务类型" Enums(tutoring_request,teaching_offer)
// @Param subject query string false "学科"
// @Param grade query string false "年级"
// @Param price_min query float64 false "最低价格"
// @Param price_max query float64 false "最高价格"
// @Param lat query float64 false "纬度"
// @Param lng query float64 false "经度"
// @Param radius query int false "搜索半径(米)"
// @Param status query string false "状态" Enums(active,paused,completed,cancelled)
// @Param keyword query string false "搜索关键词"
// @Success 200 {object} response.JSON{data=dto.TaskListResponse}
// @Router /api/v1/tasks [get]
func (h *TaskHandler) GetTaskList(c *gin.Context) {
	var query dto.TaskQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	tasks, err := h.taskService.GetTaskList(c.Request.Context(), &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取任务列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    tasks,
	})
}

// UpdateTask 更新任务
// @Summary 更新任务
// @Description 更新任务信息
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Param task body dto.UpdateTaskRequest true "任务更新信息"
// @Success 200 {object} response.JSON{data=dto.TaskResponse}
// @Failure 400 {object} response.JSON
// @Failure 403 {object} response.JSON
// @Router /api/v1/tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	task, err := h.taskService.UpdateTask(c.Request.Context(), uint(id), &req, userID)
	if err != nil {
		if err.Error() == "permission denied: not task owner" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "权限不足",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务更新成功",
		"data":    task,
	})
}

// DeleteTask 删除任务
// @Summary 删除任务
// @Description 删除任务（软删除）
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Success 200 {object} response.JSON
// @Failure 403 {object} response.JSON
// @Router /api/v1/tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	if err := h.taskService.DeleteTask(c.Request.Context(), uint(id), userID); err != nil {
		if err.Error() == "permission denied: not task owner" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "权限不足",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务删除成功",
	})
}

// UpdateTaskStatus 更新任务状态
// @Summary 更新任务状态
// @Description 切换任务状态
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Param status body dto.UpdateTaskStatusRequest true "状态更新信息"
// @Success 200 {object} response.JSON
// @Router /api/v1/tasks/{id}/status [post]
func (h *TaskHandler) UpdateTaskStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	var req dto.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	if err := h.taskService.UpdateTaskStatus(c.Request.Context(), uint(id), &req, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新任务状态失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务状态更新成功",
	})
}

// GetMyTasks 获取我发布的任务
// @Summary 获取我发布的任务
// @Description 获取当前用户发布的任务列表
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param status query string false "状态" Enums(active,paused,completed,cancelled)
// @Success 200 {object} response.JSON{data=dto.TaskListResponse}
// @Router /api/v1/tasks/my [get]
func (h *TaskHandler) GetMyTasks(c *gin.Context) {
	var query dto.TaskQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	tasks, err := h.taskService.GetMyTasks(c.Request.Context(), userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取任务列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    tasks,
	})
}

// GetTaskStats 获取任务统计
// @Summary 获取任务统计
// @Description 获取当前用户的任务统计数据
// @Tags 任务管理
// @Accept json
// @Produce json
// @Success 200 {object} response.JSON{data=dto.TaskStatsResponse}
// @Router /api/v1/tasks/stats [get]
func (h *TaskHandler) GetTaskStats(c *gin.Context) {
	userID := getUserIDFromContext(c)
	stats, err := h.taskService.GetTaskStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取统计失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    stats,
	})
}

// SearchTasks 搜索任务
// @Summary 搜索任务
// @Description 根据关键词搜索任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param keyword query string true "搜索关键词"
// @Param task_type query string false "任务类型" Enums(tutoring_request,teaching_offer)
// @Param lat query float64 false "纬度"
// @Param lng query float64 false "经度"
// @Param radius query int false "搜索半径(米)" default(5000)
// @Success 200 {object} response.JSON{data=dto.TaskListResponse}
// @Router /api/v1/tasks/search [get]
func (h *TaskHandler) SearchTasks(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "关键词不能为空",
		})
		return
	}

	var query dto.TaskQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	tasks, err := h.taskService.SearchTasks(c.Request.Context(), keyword, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "搜索任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "搜索成功",
		"data":    tasks,
	})
}

// GetRecommendations 获取推荐任务
// @Summary 获取推荐任务
// @Description 基于用户行为获取推荐任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} response.JSON{data=[]dto.TaskResponse}
// @Router /api/v1/tasks/recommend [get]
func (h *TaskHandler) GetRecommendations(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	userID := getUserIDFromContext(c)

	tasks, err := h.taskService.GetRecommendations(c.Request.Context(), userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取推荐失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    tasks,
	})
}

// GetPopularTasks 获取热门任务
// @Summary 获取热门任务
// @Description 获取申请数量最多的热门任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} response.JSON{data=[]dto.TaskResponse}
// @Router /api/v1/tasks/popular [get]
func (h *TaskHandler) GetPopularTasks(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	tasks, err := h.taskService.GetPopularTasks(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取热门任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    tasks,
	})
}

// BatchUpdateTaskStatus 批量更新任务状态
// @Summary 批量更新任务状态
// @Description 批量暂停、恢复或取消任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param action body dto.BatchTaskActionRequest true "批量操作信息"
// @Success 200 {object} response.JSON
// @Router /api/v1/tasks/batch [post]
func (h *TaskHandler) BatchUpdateTaskStatus(c *gin.Context) {
	var req dto.BatchTaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	if err := h.taskService.BatchUpdateTaskStatus(c.Request.Context(), &req, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "批量操作失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "批量操作成功",
	})
}

// CheckEligibility 检查用户是否有资格接任务
func (h *TaskHandler) CheckEligibility(c *gin.Context) {
	// 获取用户ID
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	// 从URL路径参数中获取任务ID
	taskIDStr := c.Param("id")
	taskID, err := strconv.ParseUint(taskIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
			"error":   err.Error(),
		})
		return
	}

	// 调用服务层方法检查资格
	result, err := h.taskService.CheckEligibility(c.Request.Context(), uint(taskID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "检查资格失败",
			"error":   err.Error(),
		})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "检查成功",
		"data":    result,
	})
}

// getUserIDFromContext 从上下文中获取用户ID
func getUserIDFromContext(c *gin.Context) uint {
	userID, exists := utils.GetUserIDFromContext(c)
	// 这里应该从JWT或其他认证中间件获取用户ID
	// 简化实现，实际应该从context中获取
	if !exists {
		return 0
	}
	return uint(userID)
}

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

// GetTeacherStudentTasks 获取指定老师和学生的所有任务
// @Summary 获取指定老师和学生的所有任务
// @Description 获取指定老师和学生之间的所有任务交易记录
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param teacher_id path int true "教师ID"
// @Param student_id path int true "学生ID"
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param status query string false "状态"
// @Success 200 {object} response.JSON{data=[]model.TaskTransaction}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/teachers/{teacher_id}/students/{student_id} [get]
func (h *TaskHandler) GetTeacherStudentTasks(c *gin.Context) {
	// 获取教师ID
	teacherIDStr := c.Param("teacher_id")
	teacherID, err := strconv.ParseUint(teacherIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的教师ID",
			"error":   err.Error(),
		})
		return
	}

	// 获取学生ID
	studentIDStr := c.Param("student_id")
	studentID, err := strconv.ParseUint(studentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的学生ID",
			"error":   err.Error(),
		})
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	// 获取状态参数
	status := c.Query("status")

	// 调用服务层方法
	transactions, total, err := h.taskService.GetTeacherStudentTasks(c.Request.Context(), uint(teacherID), uint(studentID), page, pageSize, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取任务失败",
			"error":   err.Error(),
		})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data": gin.H{
			"list":     transactions,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

// GetAllTasks 获取所有任务（管理员）
// @Summary 获取所有任务
// @Description 管理员获取所有任务列表，支持分页和筛选
// @Tags 管理员任务管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param task_type query string false "任务类型"
// @Param subject query string false "学科"
// @Param grade query string false "年级"
// @Param price_min query float64 false "最低价格"
// @Param price_max query float64 false "最高价格"
// @Param status query string false "状态"
// @Param keyword query string false "搜索关键词"
// @Success 200 {object} response.JSON{data=dto.TaskListResponse}
// @Failure 403 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/admin [get]
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	var query dto.TaskQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	tasks, err := h.taskService.GetTaskList(c.Request.Context(), &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取任务列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    tasks,
	})
}

// AdminUpdateTaskStatus 管理员更新任务状态
// @Summary 管理员更新任务状态
// @Description 管理员可以更新任意任务的状态
// @Tags 管理员任务管理
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Param status body dto.UpdateTaskStatusRequest true "状态更新信息"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 403 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/admin/{id}/status [post]
func (h *TaskHandler) AdminUpdateTaskStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	var req dto.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 管理员操作，不需要检查任务所有权
	if err := h.taskService.UpdateTaskStatus(c.Request.Context(), uint(id), &req, 0); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新任务状态失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务状态更新成功",
	})
}

// AdminDeleteTask 管理员删除任务
// @Summary 管理员删除任务
// @Description 管理员可以删除任意任务
// @Tags 管理员任务管理
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 403 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/admin/{id} [delete]
func (h *TaskHandler) AdminDeleteTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	// 管理员操作，不需要检查任务所有权
	if err := h.taskService.DeleteTask(c.Request.Context(), uint(id), 0); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务删除成功",
	})
}

// AdminBatchUpdateTaskStatus 管理员批量更新任务状态
// @Summary 管理员批量更新任务状态
// @Description 管理员可以批量操作任意任务
// @Tags 管理员任务管理
// @Accept json
// @Produce json
// @Param action body dto.BatchTaskActionRequest true "批量操作信息"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 403 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/admin/batch [post]
func (h *TaskHandler) AdminBatchUpdateTaskStatus(c *gin.Context) {
	var req dto.BatchTaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 管理员操作，不需要检查任务所有权
	if err := h.taskService.BatchUpdateTaskStatus(c.Request.Context(), &req, 0); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "批量操作失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "批量操作成功",
	})
}

// SaveTaskDraft 保存任务草稿
// @Summary 保存任务草稿
// @Description 保存任务草稿，用于后续编辑和提交
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param draft body dto.SaveTaskDraftRequest true "任务草稿信息"
// @Success 200 {object} response.JSON{data=dto.TaskDraftResponse}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/drafts [post]
func (h *TaskHandler) SaveTaskDraft(c *gin.Context) {
	var req dto.SaveTaskDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	draft, err := h.taskService.SaveTaskDraft(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "保存任务草稿失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务草稿保存成功",
		"data":    draft,
	})
}

// GetTaskDraft 获取任务草稿
// @Summary 获取任务草稿
// @Description 根据ID获取任务草稿
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "草稿ID"
// @Success 200 {object} response.JSON{data=dto.TaskDraftResponse}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 404 {object} response.JSON
// @Router /api/v1/tasks/drafts/{id} [get]
func (h *TaskHandler) GetTaskDraft(c *gin.Context) {
	draftID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的草稿ID",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	draft, err := h.taskService.GetTaskDraft(c.Request.Context(), uint(draftID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "草稿不存在",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取草稿成功",
		"data":    draft,
	})
}

// ListTaskDrafts 获取任务草稿列表
// @Summary 获取任务草稿列表
// @Description 获取当前用户的任务草稿列表
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Success 200 {object} response.JSON{data=dto.TaskDraftListResponse}
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/drafts [get]
func (h *TaskHandler) ListTaskDrafts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	drafts, err := h.taskService.ListTaskDrafts(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取草稿列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取草稿列表成功",
		"data":    drafts,
	})
}

// DeleteTaskDraft 删除任务草稿
// @Summary 删除任务草稿
// @Description 删除指定的任务草稿
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "草稿ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/drafts/{id} [delete]
func (h *TaskHandler) DeleteTaskDraft(c *gin.Context) {
	draftID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的草稿ID",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	if err := h.taskService.DeleteTaskDraft(c.Request.Context(), uint(draftID), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除草稿失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "草稿删除成功",
	})
}

// SaveTaskTemplate 保存任务模板
// @Summary 保存任务模板
// @Description 保存任务模板，用于快速创建相似任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param template body dto.SaveTaskTemplateRequest true "任务模板信息"
// @Success 200 {object} response.JSON{data=dto.TaskTemplateResponse}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/templates [post]
func (h *TaskHandler) SaveTaskTemplate(c *gin.Context) {
	var req dto.SaveTaskTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	template, err := h.taskService.SaveTaskTemplate(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "保存任务模板失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务模板保存成功",
		"data":    template,
	})
}

// GetTaskTemplate 获取任务模板
// @Summary 获取任务模板
// @Description 根据ID获取任务模板
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "模板ID"
// @Success 200 {object} response.JSON{data=dto.TaskTemplateResponse}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 404 {object} response.JSON
// @Router /api/v1/tasks/templates/{id} [get]
func (h *TaskHandler) GetTaskTemplate(c *gin.Context) {
	templateID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的模板ID",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	template, err := h.taskService.GetTaskTemplate(c.Request.Context(), uint(templateID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "模板不存在",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取模板成功",
		"data":    template,
	})
}

// ListTaskTemplates 获取任务模板列表
// @Summary 获取任务模板列表
// @Description 获取任务模板列表，支持筛选公开模板
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param is_public query boolean false "是否公开模板"
// @Success 200 {object} response.JSON{data=dto.TaskTemplateListResponse}
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/templates [get]
func (h *TaskHandler) ListTaskTemplates(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	var isPublic *bool
	if isPublicStr := c.Query("is_public"); isPublicStr != "" {
		val := isPublicStr == "true"
		isPublic = &val
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	templates, err := h.taskService.ListTaskTemplates(c.Request.Context(), userID, isPublic, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取模板列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取模板列表成功",
		"data":    templates,
	})
}

// DeleteTaskTemplate 删除任务模板
// @Summary 删除任务模板
// @Description 删除指定的任务模板
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path int true "模板ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/templates/{id} [delete]
func (h *TaskHandler) DeleteTaskTemplate(c *gin.Context) {
	templateID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的模板ID",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	if err := h.taskService.DeleteTaskTemplate(c.Request.Context(), uint(templateID), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除模板失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "模板删除成功",
	})
}

// CopyTask 复制任务
// @Summary 复制任务
// @Description 复制现有任务并创建新任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param copy body dto.CopyTaskRequest true "复制任务信息"
// @Success 200 {object} response.JSON{data=dto.TaskResponse}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/copy [post]
func (h *TaskHandler) CopyTask(c *gin.Context) {
	var req dto.CopyTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	task, err := h.taskService.CopyTask(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "复制任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "任务复制成功",
		"data":    task,
	})
}

// CreateTaskFromTemplate 从模板创建任务
// @Summary 从模板创建任务
// @Description 使用任务模板创建新任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param template body dto.CreateTaskFromTemplateRequest true "从模板创建任务信息"
// @Success 200 {object} response.JSON{data=dto.TaskResponse}
// @Failure 400 {object} response.JSON
// @Failure 401 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /api/v1/tasks/from-template [post]
func (h *TaskHandler) CreateTaskFromTemplate(c *gin.Context) {
	var req dto.CreateTaskFromTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	task, err := h.taskService.CreateTaskFromTemplate(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "从模板创建任务失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "从模板创建任务成功",
		"data":    task,
	})
}
