package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/service"
	"github.com/gin-gonic/gin"
)

// ApplicationRoutes 定义申请相关的路由
func (h *ApplicationHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 任务相关的申请路由
	applications := router.Group("/tasks/:id/applications")
	{

		// 需要认证的路由
		applications.Use(authMiddleware.JWTAuth())
		{
			// 公开接口
			applications.GET("", h.GetApplications)
			applications.POST("", h.CreateApplication)
		}
	}

	// 申请管理路由
	appMgmt := router.Group("/applications")
	{
		appMgmt.Use(authMiddleware.JWTAuth())
		{
			appMgmt.GET("/my", h.GetMyApplications)
			appMgmt.GET("/received", h.GetReceivedApplications)
			appMgmt.GET("/:id", h.GetApplicationDetail)
			appMgmt.POST("/:id/handle", h.HandleApplication)
			appMgmt.POST("/:id/cancel", h.CancelApplication)
			// 申请接单
			appMgmt.POST("", h.CreateApplication)
			// 查询我的申请状态
			appMgmt.GET("/my/status", h.GetMyApplicationsStatus)
		}
	}
}

// RegisterApplicationRoutes 注册申请路由的便捷函数
func RegisterApplicationRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware, applicationHandler *ApplicationHandler) {
	applicationHandler.RegisterRoutes(router, authMiddleware)
}

// ApplicationHandler 申请处理器
type ApplicationHandler struct {
	applicationService service.ApplicationService
}

// TaskApplicationStatus 任务申请状态响应结构体
type TaskApplicationStatus struct {
	TaskID uint   `json:"task_id"`
	Status string `json:"status"`
	Exists bool   `json:"exists"`
}

// NewApplicationHandler 创建申请处理器
func NewApplicationHandler(applicationService service.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{applicationService: applicationService}
}

// CreateApplication 创建申请
// @Summary 创建申请
// @Description 对任务提交申请
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param application body dto.CreateApplicationRequest true "申请信息"
// @Success 200 {object} response.JSON{data=dto.ApplicationResponse}
// @Failure 400 {object} response.JSON
// @Failure 409 {object} response.JSON
// @Router /api/v1/applications [post]
func (h *ApplicationHandler) CreateApplication(c *gin.Context) {
	var req dto.CreateApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 兼容从URL参数获取任务ID的情况（原有路由）
	idParam := c.Param("id")
	if idParam != "" && req.TaskID == 0 {
		taskID, err := strconv.ParseUint(idParam, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "无效的任务ID",
			})
			return
		}
		req.TaskID = uint(taskID)
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	application, err := h.applicationService.CreateApplication(c.Request.Context(), &req, userID, "student")
	if err != nil {
		if err.Error() == "already applied" || err.Error() == "already applied to this task" {
			c.JSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": "已申请过该任务",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建申请失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "申请创建成功",
		"data":    application,
	})
}

// GetApplications 获取任务申请列表
// @Summary 获取任务申请列表
// @Description 获取指定任务的申请列表
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param status query string false "申请状态" Enums(pending,accepted,rejected,cancelled)
// @Success 200 {object} response.JSON{data=dto.ApplicationListResponse}
// @Failure 403 {object} response.JSON
// @Router /api/v1/tasks/{id}/applications [get]
func (h *ApplicationHandler) GetApplications(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	var query dto.ApplicationQuery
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

	applications, err := h.applicationService.GetTaskApplications(c.Request.Context(), uint(taskID), userID, &query)
	// if err != nil {
	// 	if err.Error() == "permission denied: not task owner" {
	// 		c.JSON(http.StatusForbidden, gin.H{
	// 			"code":    403,
	// 			"message": "权限不足",
	// 			"error":   err.Error(),
	// 		})
	// 		return
	// 	}
	// 	c.JSON(http.StatusInternalServerError, gin.H{
	// 		"code":    500,
	// 		"message": "获取申请列表失败",
	// 		"error":   err.Error(),
	// 	})
	// 	return
	// }

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    applications,
	})
}

// GetMyApplications 获取我的申请
// @Summary 获取我的申请
// @Description 获取当前用户提交的申请列表
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param status query string false "申请状态" Enums(pending,accepted,rejected,cancelled)
// @Success 200 {object} response.JSON{data=dto.ApplicationListResponse}
// @Router /api/v1/applications/my [get]
func (h *ApplicationHandler) GetMyApplications(c *gin.Context) {
	var query dto.ApplicationQuery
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

	applications, err := h.applicationService.GetMyApplications(c.Request.Context(), userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取申请列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    applications,
	})
}

// HandleApplication 处理申请
// @Summary 处理申请
// @Description 接受或拒绝申请
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param id path int true "申请ID"
// @Param action body dto.HandleApplicationRequest true "处理信息"
// @Success 200 {object} response.JSON{data=dto.ApplicationResponse}
// @Failure 403 {object} response.JSON
// @Failure 409 {object} response.JSON
// @Router /api/v1/applications/{id}/handle [post]
func (h *ApplicationHandler) HandleApplication(c *gin.Context) {
	applicationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的申请ID",
		})
		return
	}

	var req dto.HandleApplicationRequest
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

	err = h.applicationService.HandleApplication(c.Request.Context(), uint(applicationID), &req, userID)
	if err != nil {
		if err.Error() == "permission denied: not task owner" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "权限不足",
				"error":   err.Error(),
			})
			return
		}
		if err.Error() == "task already has accepted application" {
			c.JSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": "任务已有接受的申请",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "处理申请失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "处理成功",
	})
}

// CancelApplication 取消申请
// @Summary 取消申请
// @Description 取消已提交的申请
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param id path int true "申请ID"
// @Success 200 {object} response.JSON
// @Failure 403 {object} response.JSON
// @Router /api/v1/applications/{id}/cancel [post]
func (h *ApplicationHandler) CancelApplication(c *gin.Context) {
	applicationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的申请ID",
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

	if err := h.applicationService.CancelApplication(c.Request.Context(), uint(applicationID), userID, "用户主动取消"); err != nil {
		if err.Error() == "permission denied: not application owner" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "权限不足",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "取消申请失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "取消申请成功",
	})
}

// GetApplicationDetail 获取申请详情
// @Summary 获取申请详情
// @Description 获取申请的详细信息
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param id path int true "申请ID"
// @Success 200 {object} response.JSON{data=dto.ApplicationResponse}
// @Router /api/v1/applications/{id} [get]
func (h *ApplicationHandler) GetApplicationDetail(c *gin.Context) {
	applicationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的申请ID",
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

	application, err := h.applicationService.GetApplication(c.Request.Context(), uint(applicationID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取申请详情失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    application,
	})
}

// GetMyApplicationsStatus 查询我对指定任务的申请状态
// @Summary 查询我对指定任务的申请状态
// @Description 查询当前用户对多个任务的申请状态
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param task_ids query []int true "任务ID列表"
// @Success 200 {object} response.JSON{data=[]TaskApplicationStatus}
// @Router /api/v1/applications/my/status [get]
// 请求url
func (h *ApplicationHandler) GetMyApplicationsStatus(c *gin.Context) {
	// 从查询参数中获取任务ID列表
	taskIDsStr := c.QueryArray("task_ids[]")
	if len(taskIDsStr) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "任务ID列表不能为空",
		})
		return
	}

	// 解析任务ID
	taskIDs := make([]uint, 0, len(taskIDsStr))
	for _, idStr := range taskIDsStr {
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "无效的任务ID格式: " + idStr,
			})
			return
		}
		taskIDs = append(taskIDs, uint(id))
	}

	// 获取当前用户ID
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
		})
		return
	}

	// 查询每个任务的申请状态
	results := make([]TaskApplicationStatus, 0, len(taskIDs))
	ctx := c.Request.Context()
	for _, taskID := range taskIDs {
		// 尝试获取申请状态
		application, err := h.applicationService.GetUserApplicationByTaskID(ctx, taskID, userID)
		if err != nil {
			// 如果查询出错或没有找到申请，返回不存在状态
			results = append(results, TaskApplicationStatus{
				TaskID: taskID,
				Status: "",
				Exists: false,
			})
		} else {
			// 如果找到申请，返回申请状态
			results = append(results, TaskApplicationStatus{
				TaskID: taskID,
				Status: application.Status,
				Exists: true,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    results,
	})
}

// GetReceivedApplications 获取我收到的申请列表
// @Summary 获取我收到的申请列表
// @Description 获取当前用户作为任务发布者收到的所有申请列表
// @Tags 申请管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Param status query string false "申请状态" Enums(pending,accepted,rejected,cancelled)
// @Param taskType query string false "任务类型"
// @Success 200 {object} response.JSON{data=dto.ApplicationListResponse}
// @Router /api/v1/applications/received [get]
func (h *ApplicationHandler) GetReceivedApplications(c *gin.Context) {
	var query dto.ApplicationQuery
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

	applications, err := h.applicationService.GetReceivedApplications(c.Request.Context(), userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取申请列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    applications,
	})
}
