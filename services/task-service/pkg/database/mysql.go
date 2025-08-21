package database

import (
	"fmt"
	"log"
	"os"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewMySQLDB 创建MySQL数据库连接
func NewMySQLDB(conf config.DatabaseConfig, logConf config.LogConfig) (*gorm.DB, error) {
	// 构建DSN
	mysqlConf := conf.MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=true&loc=Local",
		mysqlConf.Username,
		mysqlConf.Password,
		mysqlConf.Host,
		mysqlConf.Port,
		mysqlConf.Database,
		mysqlConf.Charset,
	)

	// 配置GORM日志
	logLevel := logger.Warn // 默认使用Warn级别
	if logConf.Level == "debug" || logConf.Level == "DEBUG" {
		logLevel = logger.Info // Debug模式下，使用Info级别打印SQL语句和参数
	} else if logConf.Level == "info" || logConf.Level == "INFO" {
		logLevel = logger.Info // Info模式下，同样打印SQL语句
	} else if logConf.Level == "warn" || logConf.Level == "WARN" {
		logLevel = logger.Warn
	} else if logConf.Level == "error" || logConf.Level == "ERROR" {
		logLevel = logger.Error
	}

	// 创建自定义logger
    newLogger := logger.New(
        log.New(os.Stdout, "[GORM] ", log.LstdFlags), // 输出到标准输出
        logger.Config{
            SlowThreshold:             200 * 1000000, // 200ms
            LogLevel:                  logLevel,      // 日志级别
            IgnoreRecordNotFoundError: false,         // 忽略ErrRecordNotFound错误
            Colorful:                  true,          // 彩色日志
        },
    )

	// 配置GORM
	gormConfig := &gorm.Config{
		Logger: newLogger,
	}

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return nil, err
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(mysqlConf.MaxIdleConns)
	sqlDB.SetMaxOpenConns(mysqlConf.MaxOpenConns)

	return db, nil
}
