package main

import (
	"fmt"
	"log"
	"github.com/edt-platform/service-edt-plat/services/comment-service/migrations"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 连接数据库
	dsn := "root:12345678@tcp(localhost:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 创建数据库
	db.Exec("CREATE DATABASE IF NOT EXISTS comment_service")
	db.Exec("USE comment_service")

	// 运行迁移
	if err := migrations.Up(db); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	fmt.Println("Migration completed successfully")
}