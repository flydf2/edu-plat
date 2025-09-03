package service

import (
	"context"
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/utils"
	"go.uber.org/zap"
)

// traceServiceImpl 追踪服务实现
type traceServiceImpl struct {
	repo        repository.TraceRepository
	config      *config.Config
	treeBuilder SpanTreeBuilder
}

// NewTraceService 创建追踪服务实例
func NewTraceService(repo repository.TraceRepository, cfg *config.Config) TraceService {
	return &traceServiceImpl{
		repo:        repo,
		config:      cfg,
		treeBuilder: NewSpanTreeBuilder(),
	}
}

// Trace 相关操作

func (s *traceServiceImpl) CreateTrace(ctx context.Context, req *request.CreateTraceRequest) (*response.TraceResponse, error) {
	// 生成追踪ID和根SpanID
	traceID := utils.GenerateTraceID()
	rootSpanID := utils.GenerateSpanID()
	startTime := utils.GetCurrentTimestamp()

	trace := &model.Trace{
		TraceID:       traceID,
		RootSpanID:    rootSpanID,
		ServiceName:   req.ServiceName,
		OperationName: req.OperationName,
		StartTime:     startTime,
		Status:        model.TraceStatusRunning,
		Tags:          model.JSON(req.Tags),
	}

	if err := s.repo.CreateTrace(ctx, trace); err != nil {
		logger.Error("Failed to create trace", zap.Error(err), zap.String("traceId", traceID))
		return nil, fmt.Errorf("failed to create trace: %w", err)
	}

	// 同时创建根Span
	rootSpan := &model.Span{
		SpanID:        rootSpanID,
		TraceID:       traceID,
		ServiceName:   req.ServiceName,
		OperationName: req.OperationName,
		StartTime:     startTime,
		Status:        model.TraceStatusRunning,
		Tags:          model.JSON(req.Tags),
	}

	if err := s.repo.CreateSpan(ctx, rootSpan); err != nil {
		logger.Error("Failed to create root span", zap.Error(err), zap.String("spanId", rootSpanID))
		return nil, fmt.Errorf("failed to create root span: %w", err)
	}

	logger.Info("Trace created successfully", zap.String("traceId", traceID), zap.String("rootSpanId", rootSpanID))

	return s.convertTraceToResponse(trace), nil
}

func (s *traceServiceImpl) GetTrace(ctx context.Context, traceID string) (*response.TraceDetailResponse, error) {
	if !utils.IsValidTraceID(traceID) {
		return nil, fmt.Errorf("invalid trace ID format")
	}

	// 获取追踪信息
	trace, err := s.repo.GetTraceByID(ctx, traceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trace: %w", err)
	}

	// 获取所有跨度
	spans, err := s.repo.GetSpansByTraceID(ctx, traceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get spans: %w", err)
	}

	// 构建跨度树
	tree := s.treeBuilder.BuildSpanTree(spans)

	// 转换响应
	traceResp := s.convertTraceToResponse(trace)
	spanResps := make([]response.SpanResponse, len(spans))
	for i, span := range spans {
		spanResps[i] = *s.convertSpanToResponse(&span)
	}

	return &response.TraceDetailResponse{
		Trace: traceResp,
		Spans: spanResps,
		Tree:  tree,
	}, nil
}

func (s *traceServiceImpl) UpdateTrace(ctx context.Context, traceID string, req *request.UpdateTraceRequest) (*response.TraceResponse, error) {
	if !utils.IsValidTraceID(traceID) {
		return nil, fmt.Errorf("invalid trace ID format")
	}

	updates := make(map[string]interface{})

	if req.EndTime > 0 {
		updates["end_time"] = req.EndTime
		// 计算持续时间
		trace, err := s.repo.GetTraceByID(ctx, traceID)
		if err == nil && trace.StartTime > 0 {
			updates["duration"] = utils.CalculateDuration(trace.StartTime, req.EndTime)
		}
	}

	if req.Status != "" {
		updates["status"] = req.Status
	}

	if req.ErrorMessage != "" {
		updates["error_message"] = req.ErrorMessage
	}

	if req.Tags != nil {
		updates["tags"] = model.JSON(req.Tags)
	}

	if len(updates) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	if err := s.repo.UpdateTrace(ctx, traceID, updates); err != nil {
		return nil, fmt.Errorf("failed to update trace: %w", err)
	}

	// 返回更新后的追踪
	trace, err := s.repo.GetTraceByID(ctx, traceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated trace: %w", err)
	}

	logger.Info("Trace updated successfully", zap.String("traceId", traceID))
	return s.convertTraceToResponse(trace), nil
}

func (s *traceServiceImpl) DeleteTrace(ctx context.Context, traceID string) error {
	if !utils.IsValidTraceID(traceID) {
		return fmt.Errorf("invalid trace ID format")
	}

	if err := s.repo.DeleteTrace(ctx, traceID); err != nil {
		return fmt.Errorf("failed to delete trace: %w", err)
	}

	logger.Info("Trace deleted successfully", zap.String("traceId", traceID))
	return nil
}

func (s *traceServiceImpl) ListTraces(ctx context.Context, req *request.QueryTraceRequest) (*response.PagedResponse, error) {
	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 1000 {
		req.PageSize = 1000
	}

	query := &model.TraceQuery{
		TraceID:       req.TraceID,
		ServiceName:   req.ServiceName,
		OperationName: req.OperationName,
		Status:        req.Status,
		StartTimeFrom: req.StartTimeFrom,
		StartTimeTo:   req.StartTimeTo,
		DurationFrom:  req.DurationFrom,
		DurationTo:    req.DurationTo,
		Page:          req.Page,
		PageSize:      req.PageSize,
		SortBy:        req.SortBy,
		SortOrder:     req.SortOrder,
	}

	traces, total, err := s.repo.ListTraces(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list traces: %w", err)
	}

	// 转换响应
	traceResps := make([]response.TraceResponse, len(traces))
	for i, trace := range traces {
		traceResps[i] = *s.convertTraceToResponse(&trace)
	}

	return response.PagedSuccess(traceResps, total, req.Page, req.PageSize), nil
}

// Span 相关操作

func (s *traceServiceImpl) CreateSpan(ctx context.Context, req *request.CreateSpanRequest) (*response.SpanResponse, error) {
	if !utils.IsValidTraceID(req.TraceID) {
		return nil, fmt.Errorf("invalid trace ID format")
	}

	// 生成SpanID
	spanID := utils.GenerateSpanID()
	startTime := utils.GetCurrentTimestamp()

	span := &model.Span{
		SpanID:        spanID,
		TraceID:       req.TraceID,
		ServiceName:   req.ServiceName,
		OperationName: req.OperationName,
		StartTime:     startTime,
		Status:        model.TraceStatusRunning,
		Tags:          model.JSON(req.Tags),
	}

	if req.ParentSpanID != "" {
		if !utils.IsValidSpanID(req.ParentSpanID) {
			return nil, fmt.Errorf("invalid parent span ID format")
		}
		span.ParentSpanID = &req.ParentSpanID
	}

	if err := s.repo.CreateSpan(ctx, span); err != nil {
		logger.Error("Failed to create span", zap.Error(err), zap.String("spanId", spanID))
		return nil, fmt.Errorf("failed to create span: %w", err)
	}

	logger.Info("Span created successfully", zap.String("spanId", spanID), zap.String("traceId", req.TraceID))
	return s.convertSpanToResponse(span), nil
}

func (s *traceServiceImpl) GetSpan(ctx context.Context, spanID string) (*response.SpanDetailResponse, error) {
	if !utils.IsValidSpanID(spanID) {
		return nil, fmt.Errorf("invalid span ID format")
	}

	// 获取跨度信息
	span, err := s.repo.GetSpanByID(ctx, spanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get span: %w", err)
	}

	// 获取事件
	events, err := s.repo.GetSpanEvents(ctx, spanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get span events: %w", err)
	}

	// 获取父跨度
	var parent *response.SpanResponse
	if span.ParentSpanID != nil {
		parentSpan, err := s.repo.GetSpanByID(ctx, *span.ParentSpanID)
		if err == nil {
			parentResp := s.convertSpanToResponse(parentSpan)
			parent = parentResp
		}
	}

	// 获取子跨度
	childSpans, err := s.repo.GetChildSpans(ctx, spanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get child spans: %w", err)
	}

	// 转换响应
	spanResp := s.convertSpanToResponse(span)
	eventResps := make([]response.SpanEventResponse, len(events))
	for i, event := range events {
		eventResps[i] = *s.convertEventToResponse(&event)
	}

	childResps := make([]response.SpanResponse, len(childSpans))
	for i, child := range childSpans {
		childResps[i] = *s.convertSpanToResponse(&child)
	}

	return &response.SpanDetailResponse{
		Span:     spanResp,
		Events:   eventResps,
		Parent:   parent,
		Children: childResps,
	}, nil
}

func (s *traceServiceImpl) UpdateSpan(ctx context.Context, spanID string, req *request.UpdateSpanRequest) (*response.SpanResponse, error) {
	if !utils.IsValidSpanID(spanID) {
		return nil, fmt.Errorf("invalid span ID format")
	}

	updates := make(map[string]interface{})

	if req.EndTime > 0 {
		updates["end_time"] = req.EndTime
		// 计算持续时间
		span, err := s.repo.GetSpanByID(ctx, spanID)
		if err == nil && span.StartTime > 0 {
			updates["duration"] = utils.CalculateDuration(span.StartTime, req.EndTime)
		}
	}

	if req.Status != "" {
		updates["status"] = req.Status
	}

	if req.ErrorMessage != "" {
		updates["error_message"] = req.ErrorMessage
	}

	if req.Tags != nil {
		updates["tags"] = model.JSON(req.Tags)
	}

	if req.Logs != nil {
		updates["logs"] = model.JSON(req.Logs)
	}

	if len(updates) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	if err := s.repo.UpdateSpan(ctx, spanID, updates); err != nil {
		return nil, fmt.Errorf("failed to update span: %w", err)
	}

	// 返回更新后的跨度
	span, err := s.repo.GetSpanByID(ctx, spanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated span: %w", err)
	}

	logger.Info("Span updated successfully", zap.String("spanId", spanID))
	return s.convertSpanToResponse(span), nil
}

func (s *traceServiceImpl) DeleteSpan(ctx context.Context, spanID string) error {
	if !utils.IsValidSpanID(spanID) {
		return fmt.Errorf("invalid span ID format")
	}

	if err := s.repo.DeleteSpan(ctx, spanID); err != nil {
		return fmt.Errorf("failed to delete span: %w", err)
	}

	logger.Info("Span deleted successfully", zap.String("spanId", spanID))
	return nil
}

func (s *traceServiceImpl) ListSpans(ctx context.Context, req *request.QuerySpanRequest) (*response.PagedResponse, error) {
	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 1000 {
		req.PageSize = 1000
	}

	query := &model.SpanQuery{
		TraceID:       req.TraceID,
		SpanID:        req.SpanID,
		ParentSpanID:  req.ParentSpanID,
		ServiceName:   req.ServiceName,
		OperationName: req.OperationName,
		Status:        req.Status,
		StartTimeFrom: req.StartTimeFrom,
		StartTimeTo:   req.StartTimeTo,
		Page:          req.Page,
		PageSize:      req.PageSize,
	}

	spans, total, err := s.repo.ListSpans(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list spans: %w", err)
	}

	// 转换响应
	spanResps := make([]response.SpanResponse, len(spans))
	for i, span := range spans {
		spanResps[i] = *s.convertSpanToResponse(&span)
	}

	return response.PagedSuccess(spanResps, total, req.Page, req.PageSize), nil
}

func (s *traceServiceImpl) GetSpansByTrace(ctx context.Context, traceID string) ([]response.SpanResponse, error) {
	if !utils.IsValidTraceID(traceID) {
		return nil, fmt.Errorf("invalid trace ID format")
	}

	spans, err := s.repo.GetSpansByTraceID(ctx, traceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get spans by trace: %w", err)
	}

	spanResps := make([]response.SpanResponse, len(spans))
	for i, span := range spans {
		spanResps[i] = *s.convertSpanToResponse(&span)
	}

	return spanResps, nil
}

// SpanEvent 相关操作

func (s *traceServiceImpl) CreateSpanEvent(ctx context.Context, req *request.CreateSpanEventRequest) (*response.SpanEventResponse, error) {
	if !utils.IsValidSpanID(req.SpanID) {
		return nil, fmt.Errorf("invalid span ID format")
	}
	if !utils.IsValidTraceID(req.TraceID) {
		return nil, fmt.Errorf("invalid trace ID format")
	}

	event := &model.SpanEvent{
		SpanID:    req.SpanID,
		TraceID:   req.TraceID,
		EventTime: utils.GetCurrentTimestamp(),
		EventName: req.EventName,
		EventData: model.JSON(req.EventData),
	}

	if err := s.repo.CreateSpanEvent(ctx, event); err != nil {
		logger.Error("Failed to create span event", zap.Error(err), zap.String("spanId", req.SpanID))
		return nil, fmt.Errorf("failed to create span event: %w", err)
	}

	logger.Info("Span event created successfully", zap.String("spanId", req.SpanID), zap.String("eventName", req.EventName))
	return s.convertEventToResponse(event), nil
}

func (s *traceServiceImpl) GetSpanEvents(ctx context.Context, spanID string) ([]response.SpanEventResponse, error) {
	if !utils.IsValidSpanID(spanID) {
		return nil, fmt.Errorf("invalid span ID format")
	}

	events, err := s.repo.GetSpanEvents(ctx, spanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get span events: %w", err)
	}

	eventResps := make([]response.SpanEventResponse, len(events))
	for i, event := range events {
		eventResps[i] = *s.convertEventToResponse(&event)
	}

	return eventResps, nil
}

// 批量操作

func (s *traceServiceImpl) BatchCreateSpans(ctx context.Context, req *request.BatchCreateSpansRequest) error {
	spans := make([]model.Span, len(req.Spans))

	for i, spanReq := range req.Spans {
		if !utils.IsValidTraceID(spanReq.TraceID) {
			return fmt.Errorf("invalid trace ID format at index %d", i)
		}

		spanID := utils.GenerateSpanID()
		startTime := utils.GetCurrentTimestamp()

		span := model.Span{
			SpanID:        spanID,
			TraceID:       spanReq.TraceID,
			ServiceName:   spanReq.ServiceName,
			OperationName: spanReq.OperationName,
			StartTime:     startTime,
			Status:        model.TraceStatusRunning,
			Tags:          model.JSON(spanReq.Tags),
		}

		if spanReq.ParentSpanID != "" {
			if !utils.IsValidSpanID(spanReq.ParentSpanID) {
				return fmt.Errorf("invalid parent span ID format at index %d", i)
			}
			span.ParentSpanID = &spanReq.ParentSpanID
		}

		spans[i] = span
	}

	if err := s.repo.BatchCreateSpans(ctx, spans); err != nil {
		return fmt.Errorf("failed to batch create spans: %w", err)
	}

	logger.Info("Batch create spans completed", zap.Int("count", len(spans)))
	return nil
}

func (s *traceServiceImpl) BatchUpdateSpans(ctx context.Context, req *request.BatchUpdateSpansRequest) error {
	updates := make(map[string]map[string]interface{})

	for _, update := range req.Updates {
		if !utils.IsValidSpanID(update.SpanID) {
			return fmt.Errorf("invalid span ID format: %s", update.SpanID)
		}

		spanUpdates := make(map[string]interface{})

		if update.Data.EndTime > 0 {
			spanUpdates["end_time"] = update.Data.EndTime
		}
		if update.Data.Status != "" {
			spanUpdates["status"] = update.Data.Status
		}
		if update.Data.ErrorMessage != "" {
			spanUpdates["error_message"] = update.Data.ErrorMessage
		}
		if update.Data.Tags != nil {
			spanUpdates["tags"] = model.JSON(update.Data.Tags)
		}
		if update.Data.Logs != nil {
			spanUpdates["logs"] = model.JSON(update.Data.Logs)
		}

		if len(spanUpdates) > 0 {
			updates[update.SpanID] = spanUpdates
		}
	}

	if len(updates) == 0 {
		return fmt.Errorf("no valid updates provided")
	}

	if err := s.repo.BatchUpdateSpans(ctx, updates); err != nil {
		return fmt.Errorf("failed to batch update spans: %w", err)
	}

	logger.Info("Batch update spans completed", zap.Int("count", len(updates)))
	return nil
}

// 统计和分析

func (s *traceServiceImpl) GetStatistics(ctx context.Context, req *request.GetStatisticsRequest) (*response.StatisticsResponse, error) {
	stats, err := s.repo.GetTraceStatistics(ctx, req.ServiceName, req.StartTimeFrom, req.StartTimeTo)
	if err != nil {
		return nil, fmt.Errorf("failed to get statistics: %w", err)
	}

	return &response.StatisticsResponse{
		TotalTraces:     stats.TotalTraces,
		SuccessTraces:   stats.SuccessTraces,
		ErrorTraces:     stats.ErrorTraces,
		SuccessRate:     stats.SuccessRate,
		ErrorRate:       1.0 - stats.SuccessRate,
		AverageDuration: stats.AverageDuration,
		P95Duration:     stats.P95Duration,
		P99Duration:     stats.P99Duration,
	}, nil
}

func (s *traceServiceImpl) GetServiceStatistics(ctx context.Context, req *request.GetStatisticsRequest) ([]response.ServiceStatisticsResponse, error) {
	stats, err := s.repo.GetServiceStatistics(ctx, req.StartTimeFrom, req.StartTimeTo)
	if err != nil {
		return nil, fmt.Errorf("failed to get service statistics: %w", err)
	}

	responses := make([]response.ServiceStatisticsResponse, len(stats))
	for i, stat := range stats {
		responses[i] = response.ServiceStatisticsResponse{
			ServiceName:     stat.ServiceName,
			TotalSpans:      stat.TotalSpans,
			SuccessSpans:    stat.SuccessSpans,
			ErrorSpans:      stat.ErrorSpans,
			SuccessRate:     stat.SuccessRate,
			ErrorRate:       1.0 - stat.SuccessRate,
			AverageDuration: stat.AverageDuration,
			P95Duration:     stat.P95Duration,
			P99Duration:     stat.P99Duration,
		}
	}

	return responses, nil
}

func (s *traceServiceImpl) GetOperationStatistics(ctx context.Context, req *request.GetStatisticsRequest) ([]response.OperationStatisticsResponse, error) {
	stats, err := s.repo.GetOperationStatistics(ctx, req.ServiceName, req.StartTimeFrom, req.StartTimeTo)
	if err != nil {
		return nil, fmt.Errorf("failed to get operation statistics: %w", err)
	}

	responses := make([]response.OperationStatisticsResponse, len(stats))
	for i, stat := range stats {
		// 分割服务名和操作名
		serviceName := req.ServiceName
		operationName := stat.ServiceName
		if req.ServiceName == "" {
			// 这里假设格式是 "service:operation"
			// 在实际实现中可能需要更复杂的解析
			serviceName = stat.ServiceName
			operationName = ""
		}

		responses[i] = response.OperationStatisticsResponse{
			ServiceName:     serviceName,
			OperationName:   operationName,
			TotalSpans:      stat.TotalSpans,
			SuccessSpans:    stat.SuccessSpans,
			ErrorSpans:      stat.ErrorSpans,
			SuccessRate:     stat.SuccessRate,
			ErrorRate:       1.0 - stat.SuccessRate,
			AverageDuration: stat.AverageDuration,
			P95Duration:     stat.P95Duration,
			P99Duration:     stat.P99Duration,
		}
	}

	return responses, nil
}

func (s *traceServiceImpl) GetServiceTopology(ctx context.Context, startTime, endTime int64) (*response.ServiceTopologyResponse, error) {
	topology, err := s.repo.GetServiceTopology(ctx, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get service topology: %w", err)
	}

	dependencies := make([]response.ServiceDependencyResponse, len(topology.Dependencies))
	for i, dep := range topology.Dependencies {
		dependencies[i] = response.ServiceDependencyResponse{
			Source:      dep.SourceService,
			Target:      dep.TargetService,
			CallCount:   dep.CallCount,
			ErrorCount:  dep.ErrorCount,
			SuccessRate: dep.SuccessRate,
			AvgDuration: dep.AvgDuration,
		}
	}

	return &response.ServiceTopologyResponse{
		Services:     topology.Services,
		Dependencies: dependencies,
	}, nil
}

func (s *traceServiceImpl) GetTimeSeries(ctx context.Context, metric, serviceName string, startTime, endTime int64, interval string) ([]response.TimeSeriesResponse, error) {
	// 解析时间间隔
	duration, err := time.ParseDuration(interval)
	if err != nil {
		return nil, fmt.Errorf("invalid interval format: %w", err)
	}

	points, err := s.repo.GetMetricTimeSeries(ctx, metric, serviceName, startTime, endTime, duration)
	if err != nil {
		return nil, fmt.Errorf("failed to get time series: %w", err)
	}

	tsPoints := make([]response.TimeSeriesPoint, len(points))
	for i, point := range points {
		tsPoints[i] = response.TimeSeriesPoint{
			Timestamp: point.Timestamp,
			Value:     point.Value,
		}
	}

	return []response.TimeSeriesResponse{
		{
			MetricName: metric,
			Points:     tsPoints,
		},
	}, nil
}

// 工具方法

func (s *traceServiceImpl) FinishTrace(ctx context.Context, traceID string, status model.TraceStatus, errorMessage string) error {
	updates := map[string]interface{}{
		"end_time": utils.GetCurrentTimestamp(),
		"status":   status,
	}

	if errorMessage != "" {
		updates["error_message"] = errorMessage
	}

	// 计算持续时间
	trace, err := s.repo.GetTraceByID(ctx, traceID)
	if err == nil && trace.StartTime > 0 {
		updates["duration"] = utils.CalculateDuration(trace.StartTime, updates["end_time"].(int64))
	}

	return s.repo.UpdateTrace(ctx, traceID, updates)
}

func (s *traceServiceImpl) FinishSpan(ctx context.Context, spanID string, status model.TraceStatus, errorMessage string) error {
	updates := map[string]interface{}{
		"end_time": utils.GetCurrentTimestamp(),
		"status":   status,
	}

	if errorMessage != "" {
		updates["error_message"] = errorMessage
	}

	// 计算持续时间
	span, err := s.repo.GetSpanByID(ctx, spanID)
	if err == nil && span.StartTime > 0 {
		updates["duration"] = utils.CalculateDuration(span.StartTime, updates["end_time"].(int64))
	}

	return s.repo.UpdateSpan(ctx, spanID, updates)
}

// 数据维护

func (s *traceServiceImpl) CleanupData(ctx context.Context, req *request.CleanupDataRequest) (*response.CleanupResponse, error) {
	result, err := s.repo.CleanupOldData(ctx, req.BeforeTime, req.DryRun)
	if err != nil {
		return nil, fmt.Errorf("failed to cleanup data: %w", err)
	}

	return &response.CleanupResponse{
		DeletedTraces: result.DeletedTraces,
		DeletedSpans:  result.DeletedSpans,
		DeletedEvents: result.DeletedEvents,
		DryRun:        req.DryRun,
	}, nil
}

func (s *traceServiceImpl) GetHealth(ctx context.Context) (*response.HealthResponse, error) {
	return &response.HealthResponse{
		Status:    "healthy",
		Version:   s.config.App.Version,
		Timestamp: time.Now().Unix(),
		Database:  "connected",
		Redis:     "connected",
	}, nil
}

// 辅助方法

func (s *traceServiceImpl) convertTraceToResponse(trace *model.Trace) *response.TraceResponse {
	resp := &response.TraceResponse{
		TraceID:       trace.TraceID,
		RootSpanID:    trace.RootSpanID,
		ServiceName:   trace.ServiceName,
		OperationName: trace.OperationName,
		StartTime:     trace.StartTime,
		EndTime:       trace.EndTime,
		Duration:      trace.Duration,
		Status:        trace.Status,
		CreatedAt:     trace.CreatedAt.Unix(),
		UpdatedAt:     trace.UpdatedAt.Unix(),
	}

	if trace.ErrorMessage != nil {
		resp.ErrorMessage = trace.ErrorMessage
	}
	if trace.Tags != nil {
		resp.Tags = map[string]interface{}(trace.Tags)
	}

	return resp
}

func (s *traceServiceImpl) convertSpanToResponse(span *model.Span) *response.SpanResponse {
	resp := &response.SpanResponse{
		SpanID:        span.SpanID,
		TraceID:       span.TraceID,
		ServiceName:   span.ServiceName,
		OperationName: span.OperationName,
		StartTime:     span.StartTime,
		EndTime:       span.EndTime,
		Duration:      span.Duration,
		Status:        span.Status,
		CreatedAt:     span.CreatedAt.Unix(),
		UpdatedAt:     span.UpdatedAt.Unix(),
	}

	if span.ParentSpanID != nil {
		resp.ParentSpanID = span.ParentSpanID
	}
	if span.ErrorMessage != nil {
		resp.ErrorMessage = span.ErrorMessage
	}
	if span.Tags != nil {
		resp.Tags = map[string]interface{}(span.Tags)
	}
	if span.Logs != nil {
		resp.Logs = map[string]interface{}(span.Logs)
	}

	return resp
}

func (s *traceServiceImpl) convertEventToResponse(event *model.SpanEvent) *response.SpanEventResponse {
	resp := &response.SpanEventResponse{
		ID:        event.ID,
		SpanID:    event.SpanID,
		TraceID:   event.TraceID,
		EventTime: event.EventTime,
		EventName: event.EventName,
		CreatedAt: event.CreatedAt.Unix(),
	}

	if event.EventData != nil {
		resp.EventData = map[string]interface{}(event.EventData)
	}

	return resp
}
