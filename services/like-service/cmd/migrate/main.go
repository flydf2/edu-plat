package main

import (
	"fmt"
	"log"

	"time"

	"github.com/edt-platform/service-edt-plat/services/message-service/migrations"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 连接数据库
	dsn := "root:12345678@tcp(localhost:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	// 配置GORM日志级别为Info，以便查看迁移过程
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 获取通用数据库对象以使用原始SQL
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database object: %v", err)
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 创建数据库
	if err := db.Exec("CREATE DATABASE IF NOT EXISTS message_service").Error; err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}

	// 切换到message_service数据库
	if err := db.Exec("USE message_service").Error; err != nil {
		log.Fatalf("Failed to select database: %v", err)
	}

	log.Println("Successfully connected to message_service database")

	// 运行文件表迁移
	if err := migrations.Up(db); err != nil {
		log.Fatalf("File table migration failed: %v", err)
	}
	
	// 运行消息服务迁移
	if err := migrations.RunMessageMigrations(db); err != nil {
		log.Fatalf("Message migration failed: %v", err)
	}

	fmt.Println("Migration completed successfully")
}
