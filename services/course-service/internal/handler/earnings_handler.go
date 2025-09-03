package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// EarningsHandler 收入管理处理器
type EarningsHandler struct {
	service service.EarningsService
}

// NewEarningsHandler 创建新的收入管理处理器
func NewEarningsHandler(service service.EarningsService) *EarningsHandler {
	return &EarningsHandler{
		service: service,
	}
}

// RegisterRoutes 注册收入管理相关路由
func (h *EarningsHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 受保护路由
	protected := router.Group("/courses/earnings")
	protected.Use(authMiddleware.JWTAuth())
	{
		// 收入概览
		protected.GET("/overview", h.GetEarningsOverview)

		// 课程收入排行
		protected.GET("/courses/ranking", h.GetCourseRankings)

		// 收入明细
		protected.GET("/details", h.GetEarningsDetails)

		// 收入趋势
		protected.GET("/trend", h.GetEarningsTrend)

		// 当前余额
		protected.GET("/balance", h.GetBalance)

		// 提现记录
		protected.GET("/withdrawals", h.GetWithdrawalHistory)

		// 提交提现申请
		protected.POST("/withdrawals", h.SubmitWithdrawal)

		// 取消提现申请
		protected.DELETE("/withdrawals/:withdrawalId", h.CancelWithdrawal)

		// 导出收入数据
		protected.GET("/export", h.ExportEarnings)

		// 收入统计报表
		protected.GET("/report", h.GetEarningsReport)
	}
}

// GetEarningsOverview 获取收入概览
func (h *EarningsHandler) GetEarningsOverview(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	overview, err := h.service.GetEarningsOverview(c.Request.Context(), teacherID)
	if err != nil {
		zap.L().Error("Failed to get earnings overview", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取收入概览失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取收入概览成功",
		"data":    overview,
	})
}

// GetCourseRankings 获取课程收入排行
func (h *EarningsHandler) GetCourseRankings(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	page, pageSize := getPaginationParams(c)

	rankings, total, err := h.service.GetCourseRankings(c.Request.Context(), teacherID, page, pageSize)
	if err != nil {
		zap.L().Error("Failed to get course rankings", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取课程收入排行失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取课程收入排行成功",
		"data": gin.H{
			"list":     rankings,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

// GetEarningsDetails 获取收入明细
func (h *EarningsHandler) GetEarningsDetails(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	page, pageSize := getPaginationParams(c)

	// 解析查询参数
	params := make(map[string]interface{})

	// 解析日期范围参数
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")
	if startDateStr != "" {
		params["startDate"] = startDateStr
	}
	if endDateStr != "" {
		params["endDate"] = endDateStr
	}

	// 解析状态参数
	status := c.Query("status")
	if status != "" {
		params["status"] = status
	}

	// 解析课程ID参数
	courseIDStr := c.Query("courseId")
	if courseIDStr != "" {
		courseID, err := strconv.ParseInt(courseIDStr, 10, 64)
		if err == nil {
			params["courseID"] = courseID
		}
	}

	details, total, err := h.service.GetEarningsDetails(c.Request.Context(), teacherID, params, page, pageSize)
	if err != nil {
		zap.L().Error("Failed to get earnings details", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取收入明细失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取收入明细成功",
		"data": gin.H{
			"list":     details,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

// GetEarningsTrend 获取收入趋势
func (h *EarningsHandler) GetEarningsTrend(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	// 解析日期范围参数，默认为过去30天
	now := time.Now()
	startDate := now.AddDate(0, 0, -30)
	endDate := now

	startDateStr := c.Query("startDate")
	if startDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			startDate = parsedDate
		}
	}

	endDateStr := c.Query("endDate")
	if endDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			endDate = parsedDate
		}
	}

	// 解析周期参数，默认为daily
	period := c.DefaultQuery("period", "daily")

	trend, err := h.service.GetEarningsTrend(c.Request.Context(), teacherID, startDate, endDate, period)
	if err != nil {
		zap.L().Error("Failed to get earnings trend", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取收入趋势失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取收入趋势成功",
		"data":    trend,
	})
}

// GetBalance 获取当前余额
func (h *EarningsHandler) GetBalance(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	balance, err := h.service.GetBalance(c.Request.Context(), teacherID)
	if err != nil {
		zap.L().Error("Failed to get balance", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取余额失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取余额成功",
		"data": gin.H{
			"balance": balance,
		},
	})
}

// GetWithdrawalHistory 获取提现记录
func (h *EarningsHandler) GetWithdrawalHistory(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	page, pageSize := getPaginationParams(c)

	history, total, err := h.service.GetWithdrawalHistory(c.Request.Context(), teacherID, page, pageSize)
	if err != nil {
		zap.L().Error("Failed to get withdrawal history", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取提现记录失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取提现记录成功",
		"data": gin.H{
			"list":     history,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

// SubmitWithdrawal 提交提现申请
func (h *EarningsHandler) SubmitWithdrawal(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	// 解析请求体
	var withdrawal model.TeacherWithdrawals
	if err := c.ShouldBindJSON(&withdrawal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid request body",
		})
		return
	}

	// 设置教师ID
	withdrawal.TeacherID = teacherID
	// 设置创建和更新时间
	now := time.Now()
	withdrawal.CreatedAt = now
	withdrawal.UpdatedAt = now

	// 提交提现申请
	err := h.service.SubmitWithdrawal(c.Request.Context(), &withdrawal)
	if err != nil {
		zap.L().Error("Failed to submit withdrawal", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "提交提现申请失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "提交提现申请成功",
		"data":    withdrawal,
	})
}

// CancelWithdrawal 取消提现申请
func (h *EarningsHandler) CancelWithdrawal(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	withdrawalIDStr := c.Param("withdrawalId")
	withdrawalID, err := strconv.ParseInt(withdrawalIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid withdrawal ID",
		})
		return
	}

	err = h.service.CancelWithdrawal(c.Request.Context(), withdrawalID, teacherID)
	if err != nil {
		zap.L().Error("Failed to cancel withdrawal", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "取消提现申请失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "取消提现申请成功",
		"data":    nil,
	})
}

// ExportEarnings 导出收入数据
func (h *EarningsHandler) ExportEarnings(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid teacher ID"})
		return
	}

	// 解析日期范围参数，默认为过去30天
	now := time.Now()
	startDate := now.AddDate(0, 0, -30)
	endDate := now

	startDateStr := c.Query("startDate")
	if startDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			startDate = parsedDate
		}
	}

	endDateStr := c.Query("endDate")
	if endDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			endDate = parsedDate
		}
	}

	data, filename, err := h.service.ExportEarnings(c.Request.Context(), teacherID, startDate, endDate)
	if err != nil {
		zap.L().Error("Failed to export earnings", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to export earnings"})
		return
	}

	// 设置响应头，触发文件下载
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Header("Content-Length", strconv.Itoa(len(data)))
	c.Writer.Write(data)
}

// GetEarningsReport 获取收入统计报表
func (h *EarningsHandler) GetEarningsReport(c *gin.Context) {
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   "Invalid teacher ID",
		})
		return
	}

	// 解析日期范围参数，默认为过去30天
	now := time.Now()
	startDate := now.AddDate(0, 0, -30)
	endDate := now

	startDateStr := c.Query("startDate")
	if startDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			startDate = parsedDate
		}
	}

	endDateStr := c.Query("endDate")
	if endDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			endDate = parsedDate
		}
	}

	report, err := h.service.GetEarningsReport(c.Request.Context(), teacherID, startDate, endDate)
	if err != nil {
		zap.L().Error("Failed to get earnings report", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取收入统计报表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取收入统计报表成功",
		"data":    report,
	})
}

// getPaginationParams 辅助函数：从请求中获取分页参数
func getPaginationParams(c *gin.Context) (int, int) {
	page := 1
	pageSize := 10

	pageStr := c.DefaultQuery("page", "1")
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	pageSizeStr := c.DefaultQuery("pageSize", "10")
	if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
		pageSize = ps
	}

	// 限制最大页大小为100
	if pageSize > 100 {
		pageSize = 100
	}

	return page, pageSize
}
