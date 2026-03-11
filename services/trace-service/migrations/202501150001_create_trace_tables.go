package migrations

import (
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
	"gorm.io/gorm"
)

// CreateTraceTables 创建追踪相关表
func CreateTraceTables(db *gorm.DB) error {
	// 创建 traces 表
	if err := db.AutoMigrate(&model.Trace{}); err != nil {
		return err
	}

	// 创建 spans 表
	if err := db.AutoMigrate(&model.Span{}); err != nil {
		return err
	}

	// 创建 span_events 表
	if err := db.AutoMigrate(&model.SpanEvent{}); err != nil {
		return err
	}

	// 手动创建索引（如果 AutoMigrate 没有正确创建）
	if err := createIndexes(db); err != nil {
		return err
	}

	return nil
}

// createIndexes 创建索引
func createIndexes(db *gorm.DB) error {
	indexes := []string{
		// traces 表索引
		"CREATE INDEX IF NOT EXISTS idx_traces_service_time ON traces(service_name, start_time)",
		"CREATE INDEX IF NOT EXISTS idx_traces_status_time ON traces(status, start_time)",
		"CREATE INDEX IF NOT EXISTS idx_traces_duration ON traces(duration)",
		"CREATE INDEX IF NOT EXISTS idx_traces_root_span ON traces(root_span_id)",

		// spans 表索引
		"CREATE INDEX IF NOT EXISTS idx_spans_trace_id ON spans(trace_id)",
		"CREATE INDEX IF NOT EXISTS idx_spans_parent_span ON spans(parent_span_id)",
		"CREATE INDEX IF NOT EXISTS idx_spans_service_operation ON spans(service_name, operation_name)",
		"CREATE INDEX IF NOT EXISTS idx_spans_start_time ON spans(start_time)",
		"CREATE INDEX IF NOT EXISTS idx_spans_status ON spans(status)",
		"CREATE INDEX IF NOT EXISTS idx_spans_duration ON spans(duration)",

		// span_events 表索引
		"CREATE INDEX IF NOT EXISTS idx_span_events_span_time ON span_events(span_id, event_time)",
		"CREATE INDEX IF NOT EXISTS idx_span_events_trace_time ON span_events(trace_id, event_time)",
		"CREATE INDEX IF NOT EXISTS idx_span_events_event_name ON span_events(event_name)",
	}

	for _, indexSQL := range indexes {
		if err := db.Exec(indexSQL).Error; err != nil {
			return err
		}
	}

	return nil
}

// DropTraceTables 删除追踪相关表
func DropTraceTables(db *gorm.DB) error {
	// 按照外键依赖顺序删除表
	tables := []string{
		"span_events",
		"spans",
		"traces",
	}

	for _, table := range tables {
		if err := db.Exec("DROP TABLE IF EXISTS " + table).Error; err != nil {
			return err
		}
	}

	return nil
}
