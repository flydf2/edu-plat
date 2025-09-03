package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TraceHandler 追踪处理器
type TraceHandler struct {
	traceService service.TraceService
}

// NewTraceHandler 创建追踪处理器
func NewTraceHandler(traceService service.TraceService) *TraceHandler {
	return &TraceHandler{
		traceService: traceService,
	}
}

// CreateTrace 创建追踪
func (h *TraceHandler) CreateTrace(c *gin.Context) {
	var req request.CreateTraceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind create trace request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	trace, err := h.traceService.CreateTrace(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to create trace", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusCreated, response.Success(trace))
}

// GetTrace 获取追踪详情
func (h *TraceHandler) GetTrace(c *gin.Context) {
	traceID := c.Param("traceId")
	if traceID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "trace ID is required"))
		return
	}

	trace, err := h.traceService.GetTrace(c.Request.Context(), traceID)
	if err != nil {
		logger.Error("Failed to get trace", zap.Error(err), zap.String("traceId", traceID))
		c.JSON(http.StatusNotFound, response.Error(response.StatusNotFound, response.MsgTraceNotFound))
		return
	}

	c.JSON(http.StatusOK, response.Success(trace))
}

// UpdateTrace 更新追踪
func (h *TraceHandler) UpdateTrace(c *gin.Context) {
	traceID := c.Param("traceId")
	if traceID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "trace ID is required"))
		return
	}

	var req request.UpdateTraceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind update trace request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	trace, err := h.traceService.UpdateTrace(c.Request.Context(), traceID, &req)
	if err != nil {
		logger.Error("Failed to update trace", zap.Error(err), zap.String("traceId", traceID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(trace))
}

// DeleteTrace 删除追踪
func (h *TraceHandler) DeleteTrace(c *gin.Context) {
	traceID := c.Param("traceId")
	if traceID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "trace ID is required"))
		return
	}

	err := h.traceService.DeleteTrace(c.Request.Context(), traceID)
	if err != nil {
		logger.Error("Failed to delete trace", zap.Error(err), zap.String("traceId", traceID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// ListTraces 查询追踪列表
func (h *TraceHandler) ListTraces(c *gin.Context) {
	var req request.QueryTraceRequest

	// 绑定查询参数
	if err := c.ShouldBindQuery(&req); err != nil {
		logger.Error("Failed to bind query trace request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid query parameters"))
		return
	}

	// 处理时间参数 - 使用公共函数转换为毫秒
	if startTimeFromStr := c.Query("startTimeFrom"); startTimeFromStr != "" {
		if startTimeFrom, err := ConvertToMillisecond(startTimeFromStr); err == nil {
			req.StartTimeFrom = startTimeFrom
		}
	}
	if startTimeToStr := c.Query("startTimeTo"); startTimeToStr != "" {
		if startTimeTo, err := ConvertToMillisecond(startTimeToStr); err == nil {
			req.StartTimeTo = startTimeTo
		}
	}
	if durationFromStr := c.Query("durationFrom"); durationFromStr != "" {
		if durationFrom, err := strconv.ParseInt(durationFromStr, 10, 64); err == nil {
			req.DurationFrom = durationFrom
		}
	}
	if durationToStr := c.Query("durationTo"); durationToStr != "" {
		if durationTo, err := strconv.ParseInt(durationToStr, 10, 64); err == nil {
			req.DurationTo = durationTo
		}
	}
	// 处理排序参数
	if sortByStr := c.Query("sortBy"); sortByStr != "" {
		req.SortBy = sortByStr
	}
	if sortOrderStr := c.Query("sortOrder"); sortOrderStr != "" {
		req.SortOrder = sortOrderStr
	}

	if traceID := c.Query("traceId"); traceID != "" {
		req.TraceID = traceID
	}
	if serviceName := c.Query("serviceName"); serviceName != "" {
		req.ServiceName = serviceName
	}
	if operationName := c.Query("operationName"); operationName != "" {
		req.OperationName = operationName
	}
	if status := c.Query("status"); status != "" {
		req.Status = model.TraceStatus(status)
	}
	if sortBy := c.Query("sortBy"); sortBy != "" {
		req.SortBy = sortBy
	} else {
		req.SortBy = "start_time"
	}
	if sortOrder := c.Query("sortOrder"); sortOrder != "" {
		req.SortOrder = sortOrder
	} else {
		req.SortOrder = "desc"
	}

	// 处理 quickSearch 参数 - 通用查询（支持链路ID、服务名称、操作名称或标签）
	if quickSearch := c.Query("quickSearch"); quickSearch != "" {
		// 根据输入内容判断可能的查询类型
		// 1. 检查是否为 traceID（假设 traceID 是 32 个字符的字符串）
		if len(quickSearch) == 32 {
			req.TraceID = quickSearch
		} else {
			// 2. 设置服务名称和操作名称的匹配
			req.ServiceName = quickSearch
			req.OperationName = quickSearch

			// 3. 支持标签查询（格式：tag:value）
			if strings.Contains(quickSearch, ":") {
				parts := strings.SplitN(quickSearch, ":", 2)
				if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
					tagKey := parts[0]
					tagValue := parts[1]

					// 初始化 Tags 映射（如果为空）
					if req.Tags == nil {
						req.Tags = make(map[string]string)
					}
					// 确保值是字符串类型
					tagValueStr := fmt.Sprintf("%v", tagValue)
					req.Tags[tagKey] = tagValueStr
				}
			}
		}
	}

	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	pagedResult, err := h.traceService.ListTraces(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to list traces", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	// 转换为前端需要的格式
	responseData := map[string]interface{}{
		"traces":   pagedResult.Data.([]response.TraceResponse),
		"total":    pagedResult.Total,
		"page":     pagedResult.Page,
		"pageSize": pagedResult.PageSize,
		"hasNext":  pagedResult.Page < pagedResult.TotalPage,
		"hasPrev":  pagedResult.Page > 1,
	}

	c.JSON(http.StatusOK, response.Success(responseData))
}

// CreateSpan 创建跨度
func (h *TraceHandler) CreateSpan(c *gin.Context) {
	var req request.CreateSpanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind create span request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	span, err := h.traceService.CreateSpan(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to create span", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusCreated, response.Success(span))
}

// GetSpan 获取跨度详情
func (h *TraceHandler) GetSpan(c *gin.Context) {
	spanID := c.Param("spanId")
	if spanID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "span ID is required"))
		return
	}

	span, err := h.traceService.GetSpan(c.Request.Context(), spanID)
	if err != nil {
		logger.Error("Failed to get span", zap.Error(err), zap.String("spanId", spanID))
		c.JSON(http.StatusNotFound, response.Error(response.StatusNotFound, response.MsgSpanNotFound))
		return
	}

	c.JSON(http.StatusOK, response.Success(span))
}

// UpdateSpan 更新跨度
func (h *TraceHandler) UpdateSpan(c *gin.Context) {
	spanID := c.Param("spanId")
	if spanID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "span ID is required"))
		return
	}

	var req request.UpdateSpanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind update span request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	span, err := h.traceService.UpdateSpan(c.Request.Context(), spanID, &req)
	if err != nil {
		logger.Error("Failed to update span", zap.Error(err), zap.String("spanId", spanID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(span))
}

// DeleteSpan 删除跨度
func (h *TraceHandler) DeleteSpan(c *gin.Context) {
	spanID := c.Param("spanId")
	if spanID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "span ID is required"))
		return
	}

	err := h.traceService.DeleteSpan(c.Request.Context(), spanID)
	if err != nil {
		logger.Error("Failed to delete span", zap.Error(err), zap.String("spanId", spanID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// ListSpans 查询跨度列表
func (h *TraceHandler) ListSpans(c *gin.Context) {
	var req request.QuerySpanRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		logger.Error("Failed to bind query span request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid query parameters"))
		return
	}

	// 处理时间参数 - 使用公共函数转换为毫秒
	if startTimeFromStr := c.Query("startTimeFrom"); startTimeFromStr != "" {
		if startTimeFrom, err := ConvertToMillisecond(startTimeFromStr); err == nil {
			req.StartTimeFrom = startTimeFrom
		}
	}
	if startTimeToStr := c.Query("startTimeTo"); startTimeToStr != "" {
		if startTimeTo, err := ConvertToMillisecond(startTimeToStr); err == nil {
			req.StartTimeTo = startTimeTo
		}
	}

	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	pagedResult, err := h.traceService.ListSpans(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to list spans", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	// 转换为前端需要的格式
	responseData := map[string]interface{}{
		"spans":    pagedResult.Data.([]response.SpanResponse),
		"total":    pagedResult.Total,
		"page":     pagedResult.Page,
		"pageSize": pagedResult.PageSize,
		"hasNext":  pagedResult.Page < pagedResult.TotalPage,
		"hasPrev":  pagedResult.Page > 1,
	}

	c.JSON(http.StatusOK, response.Success(responseData))
}

// GetSpansByTrace 获取追踪的所有跨度
func (h *TraceHandler) GetSpansByTrace(c *gin.Context) {
	traceID := c.Param("traceId")
	if traceID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "trace ID is required"))
		return
	}

	spans, err := h.traceService.GetSpansByTrace(c.Request.Context(), traceID)
	if err != nil {
		logger.Error("Failed to get spans by trace", zap.Error(err), zap.String("traceId", traceID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(spans))
}

// CreateSpanEvent 创建跨度事件
func (h *TraceHandler) CreateSpanEvent(c *gin.Context) {
	var req request.CreateSpanEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind create span event request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	event, err := h.traceService.CreateSpanEvent(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to create span event", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusCreated, response.Success(event))
}

// GetSpanEvents 获取跨度事件列表
func (h *TraceHandler) GetSpanEvents(c *gin.Context) {
	spanID := c.Param("spanId")
	if spanID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "span ID is required"))
		return
	}

	events, err := h.traceService.GetSpanEvents(c.Request.Context(), spanID)
	if err != nil {
		logger.Error("Failed to get span events", zap.Error(err), zap.String("spanId", spanID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(events))
}

// BatchCreateSpans 批量创建跨度
func (h *TraceHandler) BatchCreateSpans(c *gin.Context) {
	var req request.BatchCreateSpansRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind batch create spans request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	err := h.traceService.BatchCreateSpans(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to batch create spans", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusCreated, response.Success(nil))
}

// BatchUpdateSpans 批量更新跨度
func (h *TraceHandler) BatchUpdateSpans(c *gin.Context) {
	var req request.BatchUpdateSpansRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind batch update spans request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	err := h.traceService.BatchUpdateSpans(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to batch update spans", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// FinishTrace 完成追踪
func (h *TraceHandler) FinishTrace(c *gin.Context) {
	traceID := c.Param("traceId")
	if traceID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "trace ID is required"))
		return
	}

	var req struct {
		Status       string `json:"status" binding:"required,oneof=success error timeout"`
		ErrorMessage string `json:"errorMessage,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind finish trace request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	err := h.traceService.FinishTrace(c.Request.Context(), traceID,
		model.TraceStatus(req.Status), req.ErrorMessage)
	if err != nil {
		logger.Error("Failed to finish trace", zap.Error(err), zap.String("traceId", traceID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// FinishSpan 完成跨度
func (h *TraceHandler) FinishSpan(c *gin.Context) {
	spanID := c.Param("spanId")
	if spanID == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "span ID is required"))
		return
	}

	var req struct {
		Status       string `json:"status" binding:"required,oneof=success error timeout"`
		ErrorMessage string `json:"errorMessage,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind finish span request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	err := h.traceService.FinishSpan(c.Request.Context(), spanID,
		model.TraceStatus(req.Status), req.ErrorMessage)
	if err != nil {
		logger.Error("Failed to finish span", zap.Error(err), zap.String("spanId", spanID))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}
