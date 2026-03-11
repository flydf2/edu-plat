package handler

import (
	"net/http"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// HealthHandler 健康检查处理器
type HealthHandler struct {
	traceService service.TraceService
}

// NewHealthHandler 创建健康检查处理器
func NewHealthHandler(traceService service.TraceService) *HealthHandler {
	return &HealthHandler{
		traceService: traceService,
	}
}

// Health 健康检查
func (h *HealthHandler) Health(c *gin.Context) {
	health, err := h.traceService.GetHealth(c.Request.Context())
	if err != nil {
		logger.Error("Health check failed", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, response.ErrorWithDetail(response.StatusServiceUnavailable, "Service unhealthy", err))
		return
	}

	c.JSON(http.StatusOK, response.Success(health))
}

// CleanupData 清理数据
func (h *HealthHandler) CleanupData(c *gin.Context) {
	var req request.CleanupDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind cleanup request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "Invalid request body"))
		return
	}

	// 验证必需参数
	if req.BeforeTime == 0 {
		c.JSON(http.StatusBadRequest, response.Error(response.StatusBadRequest, "beforeTime is required"))
		return
	}

	result, err := h.traceService.CleanupData(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to cleanup data", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.ErrorWithDetail(response.StatusInternalServerError, response.MsgInternalServerError, err))
		return
	}

	c.JSON(http.StatusOK, response.Success(result))
}

// GetMetrics 获取监控指标
func (h *HealthHandler) GetMetrics(c *gin.Context) {
	// 这里可以实现 Prometheus metrics 格式的输出
	// 暂时返回简单的文本格式
	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.String(http.StatusOK, `# HELP trace_service_traces_total Total number of traces
# TYPE trace_service_traces_total counter
trace_service_traces_total 0

# HELP trace_service_spans_total Total number of spans
# TYPE trace_service_spans_total counter
trace_service_spans_total 0

# HELP trace_service_requests_total Total number of HTTP requests
# TYPE trace_service_requests_total counter
trace_service_requests_total 0

# HELP trace_service_request_duration_seconds Request duration in seconds
# TYPE trace_service_request_duration_seconds histogram
trace_service_request_duration_seconds_bucket{le="0.005"} 0
trace_service_request_duration_seconds_bucket{le="0.01"} 0
trace_service_request_duration_seconds_bucket{le="0.025"} 0
trace_service_request_duration_seconds_bucket{le="0.05"} 0
trace_service_request_duration_seconds_bucket{le="0.1"} 0
trace_service_request_duration_seconds_bucket{le="0.25"} 0
trace_service_request_duration_seconds_bucket{le="0.5"} 0
trace_service_request_duration_seconds_bucket{le="1"} 0
trace_service_request_duration_seconds_bucket{le="2.5"} 0
trace_service_request_duration_seconds_bucket{le="5"} 0
trace_service_request_duration_seconds_bucket{le="10"} 0
trace_service_request_duration_seconds_bucket{le="+Inf"} 0
trace_service_request_duration_seconds_sum 0
trace_service_request_duration_seconds_count 0
`)
}
