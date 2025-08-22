package database

import (
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/logger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitMySQL 初始化MySQL连接
func InitMySQL(cfg config.DatabaseConfig) (*gorm.DB, error) {
	// 构建DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.MySQL.Username,
		cfg.MySQL.Password,
		cfg.MySQL.Host,
		cfg.MySQL.Port,
		cfg.MySQL.Database,
	)

	// 打开数据库连接
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
	// 配置文件中没有ConnMaxLifetime字段，暂时注释掉
	// sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	// 启用日志
	// 配置文件中没有LogMode字段，默认为false
	// GORM v2使用Logger配置而不是LogMode
	// if false {
	//	db = db.Debug()
	// }

	// logger.Info("Successfully connected to database")

	return db, nil
}

// Close 关闭数据库连接
func Close(db *gorm.DB) {
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			logger.Error("Failed to get database instance: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			logger.Error("Failed to close database connection: %v", err)
		} else {
			// logger.Info("Database connection closed")
		}
	}
}
