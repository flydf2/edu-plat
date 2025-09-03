package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/migrations"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/database"
)

func main() {
	var (
		configPath = flag.String("config", "./configs/config.yaml", "配置文件路径")
		action     = flag.String("action", "migrate", "操作类型: migrate 或 rollback")
	)
	flag.Parse()

	// 加载配置
	conf, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := database.NewMySQLDB(conf.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 获取底层数据库连接
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB: %v", err)
	}
	defer sqlDB.Close()

	// 执行迁移操作
	switch *action {
	case "migrate":
		fmt.Println("Running migrations...")
		if err := migrations.RunMigrations(db); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		fmt.Println("All migrations completed successfully!")

	case "rollback":
		fmt.Println("Rolling back migrations...")
		if err := migrations.RollbackMigrations(db); err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}
		fmt.Println("All rollbacks completed successfully!")

	default:
		fmt.Printf("Unknown action: %s\n", *action)
		fmt.Println("Available actions: migrate, rollback")
		os.Exit(1)
	}
}
