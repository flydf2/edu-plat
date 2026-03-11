package config

import (
	"context"
	"fmt"
	"time"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"github.com/rs/zerolog/log"
)

// MySQLQueryLogger MySQL查询日志记录器
type MySQLQueryLogger struct {
	SlowThreshold time.Duration
	LogLevel      logger.LogLevel
	EnableSQL     bool
	EnableParams  bool
}

// NewMySQLQueryLogger 创建新的MySQL查询日志记录器
func NewMySQLQueryLogger() *MySQLQueryLogger {
	return &MySQLQueryLogger{
		SlowThreshold: time.Second,
		LogLevel:      logger.Info,
		EnableSQL:     true,
		EnableParams:  true,
	}
}

// LogMode 设置日志级别
func (l *MySQLQueryLogger) LogMode(level logger.LogLevel) logger.Interface {
	newLogger := *l
	newLogger.LogLevel = level
	return &newLogger
}

// Info 记录信息级别的日志
func (l *MySQLQueryLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Info {
		log.Info().Msgf("MySQL INFO: %s", fmt.Sprintf(msg, data...))
	}
}

// Warn 记录警告级别的日志
func (l *MySQLQueryLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Warn {
		log.Warn().Msgf("MySQL WARN: %s", fmt.Sprintf(msg, data...))
	}
}

// Error 记录错误级别的日志
func (l *MySQLQueryLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Error {
		log.Error().Msgf("MySQL ERROR: %s", fmt.Sprintf(msg, data...))
	}
}

// Trace 记录SQL查询的详细日志
func (l *MySQLQueryLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.LogLevel <= logger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()
	
	// 记录SQL查询日志
	logEvent := log.Info().
		Str("type", "mysql_query").
		Dur("duration", elapsed).
		Str("sql", sql).
		Int64("rows", rows)

	if err != nil {
		logEvent = logEvent.Err(err).Str("level", "error")
	} else if elapsed > l.SlowThreshold {
		logEvent = logEvent.Str("level", "slow")
	} else {
		logEvent = logEvent.Str("level", "normal")
	}

	logEvent.Msg("MySQL Query executed")
}

// SetupQueryMonitoring 设置查询监控
func SetupQueryMonitoring(db *gorm.DB) {
	// 监控查询操作
	db.Callback().Query().Before("gorm:query").Register("mysql_query_monitor", func(db *gorm.DB) {
		start := time.Now()
		db.Set("query_start_time", start)
		db.Set("query_type", "SELECT")
	})

	db.Callback().Query().After("gorm:query").Register("mysql_query_monitor", func(db *gorm.DB) {
		logQueryExecution(db, "SELECT")
	})

	// 监控创建操作
	db.Callback().Create().Before("gorm:create").Register("mysql_create_monitor", func(db *gorm.DB) {
		start := time.Now()
		db.Set("query_start_time", start)
		db.Set("query_type", "INSERT")
	})

	db.Callback().Create().After("gorm:create").Register("mysql_create_monitor", func(db *gorm.DB) {
		logQueryExecution(db, "INSERT")
	})

	// 监控更新操作
	db.Callback().Update().Before("gorm:update").Register("mysql_update_monitor", func(db *gorm.DB) {
		start := time.Now()
		db.Set("query_start_time", start)
		db.Set("query_type", "UPDATE")
	})

	db.Callback().Update().After("gorm:update").Register("mysql_update_monitor", func(db *gorm.DB) {
		logQueryExecution(db, "UPDATE")
	})

	// 监控删除操作
	db.Callback().Delete().Before("gorm:delete").Register("mysql_delete_monitor", func(db *gorm.DB) {
		start := time.Now()
		db.Set("query_start_time", start)
		db.Set("query_type", "DELETE")
	})

	db.Callback().Delete().After("gorm:delete").Register("mysql_delete_monitor", func(db *gorm.DB) {
		logQueryExecution(db, "DELETE")
	})

	// 监控事务操作
	db.Callback().Create().Before("gorm:begin_transaction").Register("mysql_transaction_monitor", func(db *gorm.DB) {
		log.Info().Str("type", "mysql_transaction").Str("operation", "BEGIN").Msg("MySQL Transaction started")
	})

	db.Callback().Create().After("gorm:commit_or_rollback_transaction").Register("mysql_transaction_monitor", func(db *gorm.DB) {
		if db.Error != nil {
			log.Error().Str("type", "mysql_transaction").Str("operation", "ROLLBACK").Err(db.Error).Msg("MySQL Transaction rolled back")
		} else {
			log.Info().Str("type", "mysql_transaction").Str("operation", "COMMIT").Msg("MySQL Transaction committed")
		}
	})
}

// logQueryExecution 记录查询执行日志
func logQueryExecution(db *gorm.DB, operation string) {
	if startTime, exists := db.Get("query_start_time"); exists {
		if start, ok := startTime.(time.Time); ok {
			duration := time.Since(start)
			sql := db.Statement.SQL.String()
			rows := db.RowsAffected
			
			// 构建详细的日志信息
			logEvent := log.Info().
				Str("type", "mysql_query_execution").
				Str("operation", operation).
				Str("sql", sql).
				Dur("duration", duration).
				Int64("rows_affected", rows)

			// 添加表名信息
			if db.Statement.Table != "" {
				logEvent = logEvent.Str("table", db.Statement.Table)
			}

			// 添加错误信息
			if db.Error != nil {
				logEvent = logEvent.Err(db.Error).Str("status", "error")
			} else {
				logEvent = logEvent.Str("status", "success")
			}

			// 添加性能分类
			if duration > time.Second {
				logEvent = logEvent.Str("performance", "slow")
			} else if duration > 100*time.Millisecond {
				logEvent = logEvent.Str("performance", "medium")
			} else {
				logEvent = logEvent.Str("performance", "fast")
			}

			logEvent.Msg("MySQL Query executed")
		}
	}
}

// LogSlowQueries 记录慢查询日志
func LogSlowQueries(db *gorm.DB, threshold time.Duration) {
	db.Callback().Query().After("gorm:query").Register("mysql_slow_query_logger", func(db *gorm.DB) {
		if startTime, exists := db.Get("query_start_time"); exists {
			if start, ok := startTime.(time.Time); ok {
				duration := time.Since(start)
				if duration > threshold {
					sql := db.Statement.SQL.String()
					rows := db.RowsAffected
					
					log.Warn().
						Str("type", "mysql_slow_query").
						Str("sql", sql).
						Dur("duration", duration).
						Int64("rows_affected", rows).
						Str("table", db.Statement.Table).
						Dur("threshold", threshold).
						Msg("MySQL Slow query detected")
				}
			}
		}
	})
}
