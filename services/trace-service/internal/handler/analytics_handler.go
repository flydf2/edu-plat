package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AnalyticsHandler 分析处理器
type AnalyticsHandler struct {
	traceService service.TraceService
}

// NewAnalyticsHandler 创建分析处理器
func NewAnalyticsHandler(traceService service.TraceService) *AnalyticsHandler {
	return &AnalyticsHandler{
		traceService: traceService,
	}
}

// GetStatistics 获取统计信息
func (h *AnalyticsHandler) GetStatistics(c *gin.Context) {
	var req request.GetStatisticsRequest

	// 绑定查询参数
	if err := c.ShouldBindQuery(&req); err != nil {
		logger.Error("Failed to bind statistics request", zap.Error(err))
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

	// 验证必需参数
	if req.StartTimeFrom == 0 || req.StartTimeTo == 0 {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "startTimeFrom and startTimeTo are required"))
		return
	}

	stats, err := h.traceService.GetStatistics(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to get statistics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(stats))
}

// GetServiceStatistics 获取服务统计信息
func (h *AnalyticsHandler) GetServiceStatistics(c *gin.Context) {
	var req request.GetStatisticsRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		logger.Error("Failed to bind service statistics request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid query parameters"))
		return
	}

	// 处理时间参数 - 从秒转换为毫秒
	if startTimeFromStr := c.Query("startTimeFrom"); startTimeFromStr != "" {
		if startTimeFrom, err := strconv.ParseInt(startTimeFromStr, 10, 64); err == nil {
			req.StartTimeFrom = startTimeFrom * 1000 // 秒转毫秒
		}
	}
	if startTimeToStr := c.Query("startTimeTo"); startTimeToStr != "" {
		if startTimeTo, err := strconv.ParseInt(startTimeToStr, 10, 64); err == nil {
			req.StartTimeTo = startTimeTo * 1000 // 秒转毫秒
		}
	}

	if req.StartTimeFrom == 0 || req.StartTimeTo == 0 {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "startTimeFrom and startTimeTo are required"))
		return
	}

	stats, err := h.traceService.GetServiceStatistics(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to get service statistics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(stats))
}

// GetOperationStatistics 获取操作统计信息
func (h *AnalyticsHandler) GetOperationStatistics(c *gin.Context) {
	var req request.GetStatisticsRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		logger.Error("Failed to bind operation statistics request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid query parameters"))
		return
	}

	// 处理时间参数 - 从秒转换为毫秒
	if startTimeFromStr := c.Query("startTimeFrom"); startTimeFromStr != "" {
		if startTimeFrom, err := strconv.ParseInt(startTimeFromStr, 10, 64); err == nil {
			req.StartTimeFrom = startTimeFrom * 1000 // 秒转毫秒
		}
	}
	if startTimeToStr := c.Query("startTimeTo"); startTimeToStr != "" {
		if startTimeTo, err := strconv.ParseInt(startTimeToStr, 10, 64); err == nil {
			req.StartTimeTo = startTimeTo * 1000 // 秒转毫秒
		}
	}

	if req.StartTimeFrom == 0 || req.StartTimeTo == 0 {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "startTimeFrom and startTimeTo are required"))
		return
	}

	stats, err := h.traceService.GetOperationStatistics(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to get operation statistics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(stats))
}

// GetServiceTopology 获取服务拓扑
func (h *AnalyticsHandler) GetServiceTopology(c *gin.Context) {
	startTimeFromStr := c.Query("startTimeFrom")
	startTimeToStr := c.Query("startTimeTo")

	if startTimeFromStr == "" || startTimeToStr == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "startTimeFrom and startTimeTo are required"))
		return
	}

	startTimeFrom, err := ConvertToMillisecond(startTimeFromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid startTimeFrom format"))
		return
	}

	startTimeTo, err := ConvertToMillisecond(startTimeToStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid startTimeTo format"))
		return
	}

	topology, err := h.traceService.GetServiceTopology(c.Request.Context(), startTimeFrom, startTimeTo)
	if err != nil {
		logger.Error("Failed to get service topology", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(topology))
}

// GetTimeSeries 获取时序数据
func (h *AnalyticsHandler) GetTimeSeries(c *gin.Context) {
	metric := c.Query("metric")
	serviceName := c.Query("serviceName")
	startTimeFromStr := c.Query("startTimeFrom")
	startTimeToStr := c.Query("startTimeTo")
	interval := c.Query("interval")

	// 验证必需参数
	if metric == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "metric is required"))
		return
	}
	if startTimeFromStr == "" || startTimeToStr == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "startTimeFrom and startTimeTo are required"))
		return
	}
	if interval == "" {
		interval = "1h" // 默认1小时间隔
	}

	startTimeFrom, err := ConvertToMillisecond(startTimeFromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid startTimeFrom format"))
		return
	}

	startTimeTo, err := ConvertToMillisecond(startTimeToStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid startTimeTo format"))
		return
	}

	timeSeries, err := h.traceService.GetTimeSeries(c.Request.Context(), metric, serviceName, startTimeFrom, startTimeTo, interval)
	if err != nil {
		logger.Error("Failed to get time series", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(timeSeries))
}

// GetComprehensiveStatistics 获取综合统计数据（包含所有指标）
func (h *AnalyticsHandler) GetComprehensiveStatistics(c *gin.Context) {
	startTimeFromStr := c.Query("startTimeFrom")
	startTimeToStr := c.Query("startTimeTo")
	serviceName := c.Query("serviceName")

	if startTimeFromStr == "" || startTimeToStr == "" {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "startTimeFrom and startTimeTo are required"))
		return
	}

	startTimeFrom, err := ConvertToMillisecond(startTimeFromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid startTimeFrom format"))
		return
	}

	startTimeTo, err := ConvertToMillisecond(startTimeToStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid startTimeTo format"))
		return
	}

	// 构建请求参数
	req := &request.GetStatisticsRequest{
		StartTimeFrom: startTimeFrom,
		StartTimeTo:   startTimeTo,
		ServiceName:   serviceName,
	}

	// 并行获取所有统计数据
	overviewChan := make(chan *response.StatisticsResponse, 1)
	servicesChan := make(chan []response.ServiceStatisticsResponse, 1)
	pvChan := make(chan []response.TimeSeriesResponse, 1)
	uvChan := make(chan []response.TimeSeriesResponse, 1)
	durationChan := make(chan []response.TimeSeriesResponse, 1)
	errorRateChan := make(chan []response.TimeSeriesResponse, 1)
	topologyChan := make(chan *response.ServiceTopologyResponse, 1)
	errorChan := make(chan error, 7)

	// 启动goroutine获取各种统计数据
	go func() {
		overview, err := h.traceService.GetStatistics(c.Request.Context(), req)
		if err != nil {
			errorChan <- err
			return
		}
		overviewChan <- overview
	}()

	go func() {
		services, err := h.traceService.GetServiceStatistics(c.Request.Context(), req)
		if err != nil {
			errorChan <- err
			return
		}
		servicesChan <- services
	}()

	go func() {
		pv, err := h.traceService.GetTimeSeries(c.Request.Context(), "pv", serviceName, startTimeFrom, startTimeTo, "1h")
		if err != nil {
			errorChan <- err
			return
		}
		pvChan <- pv
	}()

	go func() {
		uv, err := h.traceService.GetTimeSeries(c.Request.Context(), "uv", serviceName, startTimeFrom, startTimeTo, "1h")
		if err != nil {
			errorChan <- err
			return
		}
		uvChan <- uv
	}()

	go func() {
		duration, err := h.traceService.GetTimeSeries(c.Request.Context(), "duration", serviceName, startTimeFrom, startTimeTo, "1h")
		if err != nil {
			errorChan <- err
			return
		}
		durationChan <- duration
	}()

	go func() {
		errorRate, err := h.traceService.GetTimeSeries(c.Request.Context(), "error_rate", serviceName, startTimeFrom, startTimeTo, "1h")
		if err != nil {
			errorChan <- err
			return
		}
		errorRateChan <- errorRate
	}()

	go func() {
		topology, err := h.traceService.GetServiceTopology(c.Request.Context(), startTimeFrom, startTimeTo)
		if err != nil {
			errorChan <- err
			return
		}
		topologyChan <- topology
	}()

	// 收集结果
	var overview *response.StatisticsResponse
	var services []response.ServiceStatisticsResponse
	var pv []response.TimeSeriesResponse
	var uv []response.TimeSeriesResponse
	var duration []response.TimeSeriesResponse
	var errorRate []response.TimeSeriesResponse
	var topology *response.ServiceTopologyResponse

	// 等待所有goroutine完成
	for i := 0; i < 7; i++ {
		select {
		case err := <-errorChan:
			logger.Error("Failed to get comprehensive statistics", zap.Error(err))
			c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
			return
		case overview = <-overviewChan:
		case services = <-servicesChan:
		case pv = <-pvChan:
		case uv = <-uvChan:
		case duration = <-durationChan:
		case errorRate = <-errorRateChan:
		case topology = <-topologyChan:
		}
	}

	// 构建综合响应
	comprehensiveResponse := map[string]interface{}{
		"overview":  overview,
		"services":  services,
		"pv":        pv,
		"uv":        uv,
		"duration":  duration,
		"errorRate": errorRate,
		"topology":  topology,
	}

	c.JSON(http.StatusOK, response.Success(comprehensiveResponse))
}
