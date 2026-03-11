package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// traceRepositoryImpl 追踪仓库实现
type traceRepositoryImpl struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewTraceRepository 创建追踪仓库实例
func NewTraceRepository(db *gorm.DB, redis *redis.Client) TraceRepository {
	return &traceRepositoryImpl{
		db:    db,
		redis: redis,
	}
}

// Trace 相关操作

func (r *traceRepositoryImpl) CreateTrace(ctx context.Context, trace *model.Trace) error {
	return r.db.WithContext(ctx).Create(trace).Error
}

func (r *traceRepositoryImpl) GetTraceByID(ctx context.Context, traceID string) (*model.Trace, error) {
	var trace model.Trace
	err := r.db.WithContext(ctx).Where("trace_id = ?", traceID).First(&trace).Error
	if err != nil {
		return nil, err
	}
	return &trace, nil
}

func (r *traceRepositoryImpl) UpdateTrace(ctx context.Context, traceID string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&model.Trace{}).Where("trace_id = ?", traceID).Updates(updates).Error
}

func (r *traceRepositoryImpl) DeleteTrace(ctx context.Context, traceID string) error {
	return r.db.WithContext(ctx).Where("trace_id = ?", traceID).Delete(&model.Trace{}).Error
}

func (r *traceRepositoryImpl) ListTraces(ctx context.Context, query *model.TraceQuery) ([]model.Trace, int64, error) {
	db := r.db.WithContext(ctx).Model(&model.Trace{})

	// 构建查询条件
	if query.TraceID != "" {
		db = db.Where("trace_id = ?", query.TraceID)
	}
	if query.ServiceName != "" {
		db = db.Where("service_name LIKE ?", "%"+query.ServiceName+"%")
	}
	if query.OperationName != "" {
		db = db.Where("operation_name LIKE ?", "%"+query.OperationName+"%")
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	// 处理标签查询
	if len(query.Tags) > 0 {
		for key, value := range query.Tags {
			tagKey := key
			tagValue := value
			// 使用 JSON 函数查询标签
			sql := "JSON_EXTRACT(tags, '$." + tagKey + "') = ?"
			db = db.Where(sql, tagValue)
		}
	}
	if query.StartTimeFrom > 0 {
		db = db.Where("start_time >= ?", query.StartTimeFrom)
	}
	if query.StartTimeTo > 0 {
		db = db.Where("start_time <= ?", query.StartTimeTo)
	}
	if query.DurationFrom > 0 {
		db = db.Where("duration >= ?", query.DurationFrom)
	}
	if query.DurationTo > 0 {
		db = db.Where("duration <= ?", query.DurationTo)
	}

	// 查询总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 排序
	sortBy := "start_time"
	if query.SortBy != "" {
		sortBy = query.SortBy
	}
	sortOrder := "desc"
	if query.SortOrder != "" {
		sortOrder = query.SortOrder
	}
	db = db.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))

	// 分页
	if query.Page > 0 && query.PageSize > 0 {
		offset := (query.Page - 1) * query.PageSize
		db = db.Offset(offset).Limit(query.PageSize)
	}

	var traces []model.Trace
	err := db.Find(&traces).Error
	return traces, total, err
}

// Span 相关操作

func (r *traceRepositoryImpl) CreateSpan(ctx context.Context, span *model.Span) error {
	return r.db.WithContext(ctx).Create(span).Error
}

func (r *traceRepositoryImpl) GetSpanByID(ctx context.Context, spanID string) (*model.Span, error) {
	var span model.Span
	err := r.db.WithContext(ctx).Where("span_id = ?", spanID).First(&span).Error
	if err != nil {
		return nil, err
	}
	return &span, nil
}

func (r *traceRepositoryImpl) UpdateSpan(ctx context.Context, spanID string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&model.Span{}).Where("span_id = ?", spanID).Updates(updates).Error
}

func (r *traceRepositoryImpl) DeleteSpan(ctx context.Context, spanID string) error {
	return r.db.WithContext(ctx).Where("span_id = ?", spanID).Delete(&model.Span{}).Error
}

func (r *traceRepositoryImpl) ListSpans(ctx context.Context, query *model.SpanQuery) ([]model.Span, int64, error) {
	db := r.db.WithContext(ctx).Model(&model.Span{})

	// 构建查询条件
	if query.TraceID != "" {
		db = db.Where("trace_id = ?", query.TraceID)
	}
	if query.SpanID != "" {
		db = db.Where("span_id = ?", query.SpanID)
	}
	if query.ParentSpanID != "" {
		db = db.Where("parent_span_id = ?", query.ParentSpanID)
	}
	if query.ServiceName != "" {
		db = db.Where("service_name = ?", query.ServiceName)
	}
	if query.OperationName != "" {
		db = db.Where("operation_name = ?", query.OperationName)
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.StartTimeFrom > 0 {
		db = db.Where("start_time >= ?", query.StartTimeFrom)
	}
	if query.StartTimeTo > 0 {
		db = db.Where("start_time <= ?", query.StartTimeTo)
	}

	// 查询总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 排序和分页
	db = db.Order("start_time asc")
	if query.Page > 0 && query.PageSize > 0 {
		offset := (query.Page - 1) * query.PageSize
		db = db.Offset(offset).Limit(query.PageSize)
	}

	var spans []model.Span
	err := db.Find(&spans).Error
	return spans, total, err
}

func (r *traceRepositoryImpl) GetSpansByTraceID(ctx context.Context, traceID string) ([]model.Span, error) {
	var spans []model.Span
	err := r.db.WithContext(ctx).Where("trace_id = ?", traceID).Order("start_time asc").Find(&spans).Error
	return spans, err
}

func (r *traceRepositoryImpl) GetChildSpans(ctx context.Context, parentSpanID string) ([]model.Span, error) {
	var spans []model.Span
	err := r.db.WithContext(ctx).Where("parent_span_id = ?", parentSpanID).Order("start_time asc").Find(&spans).Error
	return spans, err
}

// SpanEvent 相关操作

func (r *traceRepositoryImpl) CreateSpanEvent(ctx context.Context, event *model.SpanEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *traceRepositoryImpl) GetSpanEvents(ctx context.Context, spanID string) ([]model.SpanEvent, error) {
	var events []model.SpanEvent
	err := r.db.WithContext(ctx).Where("span_id = ?", spanID).Order("event_time asc").Find(&events).Error
	return events, err
}

func (r *traceRepositoryImpl) DeleteSpanEvents(ctx context.Context, spanID string) error {
	return r.db.WithContext(ctx).Where("span_id = ?", spanID).Delete(&model.SpanEvent{}).Error
}

// 批量操作

func (r *traceRepositoryImpl) BatchCreateSpans(ctx context.Context, spans []model.Span) error {
	return r.db.WithContext(ctx).CreateInBatches(spans, 100).Error
}

func (r *traceRepositoryImpl) BatchUpdateSpans(ctx context.Context, updates map[string]map[string]interface{}) error {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for spanID, update := range updates {
		if err := tx.Model(&model.Span{}).Where("span_id = ?", spanID).Updates(update).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

func (r *traceRepositoryImpl) BatchCreateSpanEvents(ctx context.Context, events []model.SpanEvent) error {
	return r.db.WithContext(ctx).CreateInBatches(events, 100).Error
}

// 统计查询

func (r *traceRepositoryImpl) GetTraceStatistics(ctx context.Context, serviceName string, startTime, endTime int64) (*model.TraceStatistics, error) {
	db := r.db.WithContext(ctx).Model(&model.Trace{})

	if serviceName != "" {
		db = db.Where("service_name = ?", serviceName)
	}
	if startTime > 0 {
		db = db.Where("start_time >= ?", startTime)
	}
	if endTime > 0 {
		db = db.Where("start_time <= ?", endTime)
	}

	var stats model.TraceStatistics

	// 总数统计
	if err := db.Count(&stats.TotalTraces).Error; err != nil {
		return nil, err
	}

	// 成功数统计
	if err := db.Where("status = ?", model.TraceStatusSuccess).Count(&stats.SuccessTraces).Error; err != nil {
		return nil, err
	}

	// 错误数统计
	if err := db.Where("status = ?", model.TraceStatusError).Count(&stats.ErrorTraces).Error; err != nil {
		return nil, err
	}

	// 计算成功率
	if stats.TotalTraces > 0 {
		stats.SuccessRate = float64(stats.SuccessTraces) / float64(stats.TotalTraces)
	}

	// 平均持续时间
	var avgDuration sql.NullFloat64
	if err := db.Select("AVG(duration)").Where("duration > 0").Scan(&avgDuration).Error; err != nil {
		return nil, err
	}
	if avgDuration.Valid {
		stats.AverageDuration = int64(avgDuration.Float64)
	}

	// P95持续时间
	var p95Duration int64
	if err := db.Select("duration").Where("duration > 0").Order("duration desc").
		Offset(int(float64(stats.TotalTraces) * 0.05)).Limit(1).Scan(&p95Duration).Error; err == nil {
		stats.P95Duration = p95Duration
	}

	// P99持续时间
	var p99Duration int64
	if err := db.Select("duration").Where("duration > 0").Order("duration desc").
		Offset(int(float64(stats.TotalTraces) * 0.01)).Limit(1).Scan(&p99Duration).Error; err == nil {
		stats.P99Duration = p99Duration
	}

	return &stats, nil
}

func (r *traceRepositoryImpl) GetServiceStatistics(ctx context.Context, startTime, endTime int64) ([]model.ServiceStatistics, error) {
	db := r.db.WithContext(ctx).Model(&model.Span{})

	if startTime > 0 {
		db = db.Where("start_time >= ?", startTime)
	}
	if endTime > 0 {
		db = db.Where("start_time <= ?", endTime)
	}

	var results []struct {
		ServiceName     string  `json:"service_name"`
		TotalSpans      int64   `json:"total_spans"`
		SuccessSpans    int64   `json:"success_spans"`
		ErrorSpans      int64   `json:"error_spans"`
		AverageDuration float64 `json:"average_duration"`
	}

	err := db.Select(`
		service_name,
		COUNT(*) as total_spans,
		SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_spans,
		SUM(CASE WHEN status = 'error' THEN 1 ELSE 0 END) as error_spans,
		COALESCE(AVG(duration), 0) as average_duration
	`).Group("service_name").Scan(&results).Error

	if err != nil {
		return nil, err
	}

	var stats []model.ServiceStatistics
	for _, result := range results {
		stat := model.ServiceStatistics{
			ServiceName:     result.ServiceName,
			TotalSpans:      result.TotalSpans,
			SuccessSpans:    result.SuccessSpans,
			ErrorSpans:      result.ErrorSpans,
			AverageDuration: int64(result.AverageDuration),
		}

		if stat.TotalSpans > 0 {
			stat.SuccessRate = float64(stat.SuccessSpans) / float64(stat.TotalSpans)
		}

		stats = append(stats, stat)
	}

	return stats, nil
}

func (r *traceRepositoryImpl) GetOperationStatistics(ctx context.Context, serviceName string, startTime, endTime int64) ([]model.ServiceStatistics, error) {
	db := r.db.WithContext(ctx).Model(&model.Span{})

	if serviceName != "" {
		db = db.Where("service_name = ?", serviceName)
	}
	if startTime > 0 {
		db = db.Where("start_time >= ?", startTime)
	}
	if endTime > 0 {
		db = db.Where("start_time <= ?", endTime)
	}

	var results []struct {
		ServiceName     string  `json:"service_name"`
		OperationName   string  `json:"operation_name"`
		TotalSpans      int64   `json:"total_spans"`
		SuccessSpans    int64   `json:"success_spans"`
		ErrorSpans      int64   `json:"error_spans"`
		AverageDuration float64 `json:"average_duration"`
	}

	err := db.Select(`
		service_name,
		operation_name,
		COUNT(*) as total_spans,
		SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_spans,
		SUM(CASE WHEN status = 'error' THEN 1 ELSE 0 END) as error_spans,
		AVG(duration) as average_duration
	`).Group("service_name, operation_name").Scan(&results).Error

	if err != nil {
		return nil, err
	}

	var stats []model.ServiceStatistics
	for _, result := range results {
		stat := model.ServiceStatistics{
			ServiceName:     result.ServiceName + ":" + result.OperationName,
			TotalSpans:      result.TotalSpans,
			SuccessSpans:    result.SuccessSpans,
			ErrorSpans:      result.ErrorSpans,
			AverageDuration: int64(result.AverageDuration),
		}

		if stat.TotalSpans > 0 {
			stat.SuccessRate = float64(stat.SuccessSpans) / float64(stat.TotalSpans)
		}

		stats = append(stats, stat)
	}

	return stats, nil
}

// 依赖关系分析

func (r *traceRepositoryImpl) GetServiceDependencies(ctx context.Context, startTime, endTime int64) ([]ServiceDependency, error) {
	query := `
		SELECT 
			parent_spans.service_name as source_service,
			child_spans.service_name as target_service,
			COUNT(*) as call_count,
			SUM(CASE WHEN child_spans.status = 'error' THEN 1 ELSE 0 END) as error_count,
			AVG(child_spans.duration) as avg_duration
		FROM trace_service_spans parent_spans
		JOIN trace_service_spans child_spans ON parent_spans.span_id = child_spans.parent_span_id
		WHERE parent_spans.service_name != child_spans.service_name
	`

	if startTime > 0 {
		query += fmt.Sprintf(" AND child_spans.start_time >= %d", startTime)
	}
	if endTime > 0 {
		query += fmt.Sprintf(" AND child_spans.start_time <= %d", endTime)
	}

	query += " GROUP BY parent_spans.service_name, child_spans.service_name"

	var results []struct {
		SourceService string  `json:"source_service"`
		TargetService string  `json:"target_service"`
		CallCount     int64   `json:"call_count"`
		ErrorCount    int64   `json:"error_count"`
		AvgDuration   float64 `json:"avg_duration"`
	}

	err := r.db.WithContext(ctx).Raw(query).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	var dependencies []ServiceDependency
	for _, result := range results {
		dep := ServiceDependency{
			SourceService: result.SourceService,
			TargetService: result.TargetService,
			CallCount:     result.CallCount,
			ErrorCount:    result.ErrorCount,
			AvgDuration:   int64(result.AvgDuration),
		}

		if dep.CallCount > 0 {
			dep.SuccessRate = float64(dep.CallCount-dep.ErrorCount) / float64(dep.CallCount)
		}

		dependencies = append(dependencies, dep)
	}

	return dependencies, nil
}

func (r *traceRepositoryImpl) GetServiceTopology(ctx context.Context, startTime, endTime int64) (*ServiceTopology, error) {
	// 获取所有服务
	db := r.db.WithContext(ctx).Model(&model.Span{})
	if startTime > 0 {
		db = db.Where("start_time >= ?", startTime)
	}
	if endTime > 0 {
		db = db.Where("start_time <= ?", endTime)
	}

	var services []string
	err := db.Distinct("service_name").Pluck("service_name", &services).Error
	if err != nil {
		return nil, err
	}

	// 获取依赖关系
	dependencies, err := r.GetServiceDependencies(ctx, startTime, endTime)
	if err != nil {
		return nil, err
	}

	return &ServiceTopology{
		Services:     services,
		Dependencies: dependencies,
	}, nil
}

// 时序数据

func (r *traceRepositoryImpl) GetMetricTimeSeries(ctx context.Context, metric string, serviceName string, startTime, endTime int64, interval time.Duration) ([]TimeSeriesPoint, error) {
	intervalSeconds := int64(interval.Seconds())

	db := r.db.WithContext(ctx)
	table := "trace_service_spans"
	if metric == "trace_count" {
		table = "trace_service_tracetraces"
	}

	query := fmt.Sprintf(`
		SELECT 
			FLOOR(start_time / %d) * %d as bucket,
			COUNT(*) as value
		FROM %s
		WHERE start_time >= ? AND start_time <= ?
	`, intervalSeconds*1000000, intervalSeconds*1000000, table) // 转换为微秒

	if serviceName != "" {
		query += " AND service_name = ?"
	}

	query += " GROUP BY bucket ORDER BY bucket"

	var args []interface{}
	args = append(args, startTime, endTime)
	if serviceName != "" {
		args = append(args, serviceName)
	}

	var results []struct {
		Bucket int64   `json:"bucket"`
		Value  float64 `json:"value"`
	}

	err := db.Raw(query, args...).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	var points []TimeSeriesPoint
	for _, result := range results {
		points = append(points, TimeSeriesPoint{
			Timestamp: result.Bucket,
			Value:     result.Value,
		})
	}

	return points, nil
}

// 数据维护

func (r *traceRepositoryImpl) CleanupOldData(ctx context.Context, beforeTime int64, dryRun bool) (*CleanupResult, error) {
	result := &CleanupResult{}

	// 计算要删除的数据量
	var traceCount, spanCount, eventCount int64

	err := r.db.WithContext(ctx).Model(&model.Trace{}).Where("start_time < ?", beforeTime).Count(&traceCount).Error
	if err != nil {
		return nil, err
	}

	err = r.db.WithContext(ctx).Model(&model.Span{}).Where("start_time < ?", beforeTime).Count(&spanCount).Error
	if err != nil {
		return nil, err
	}

	err = r.db.WithContext(ctx).Model(&model.SpanEvent{}).Where("event_time < ?", beforeTime).Count(&eventCount).Error
	if err != nil {
		return nil, err
	}

	result.DeletedTraces = traceCount
	result.DeletedSpans = spanCount
	result.DeletedEvents = eventCount

	if dryRun {
		return result, nil
	}

	// 实际删除数据
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 删除事件
	if err := tx.Where("event_time < ?", beforeTime).Delete(&model.SpanEvent{}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 删除跨度
	if err := tx.Where("start_time < ?", beforeTime).Delete(&model.Span{}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 删除追踪
	if err := tx.Where("start_time < ?", beforeTime).Delete(&model.Trace{}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return result, tx.Commit().Error
}

func (r *traceRepositoryImpl) OptimizeDatabase(ctx context.Context) error {
	tables := []string{"traces", "spans", "span_events"}

	for _, table := range tables {
		if err := r.db.WithContext(ctx).Exec(fmt.Sprintf("ANALYZE TABLE %s", table)).Error; err != nil {
			return err
		}
	}

	return nil
}
