package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/trace-service/migrations"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	var (
		configPath = flag.String("config", "configs/config.yaml", "Path to config file")
		action     = flag.String("action", "up", "Migration action: up, down, rollback")
		version    = flag.String("version", "", "Specific migration version for rollback")
		help       = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	// 加载配置
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	if err := logger.InitLogger(cfg.Logging); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// 连接数据库
	db, err := database.NewMySQLConnection(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// 执行迁移操作
	switch *action {
	case "up":
		logger.Info("Running migrations...")
		if err := migrations.RunMigrations(db); err != nil {
			logger.Fatal("Failed to run migrations", zap.Error(err))
		}
		logger.Info("Migrations completed successfully")

	case "rollback":
		if *version == "" {
			logger.Fatal("Version is required for rollback")
		}
		logger.Info("Rolling back migration", zap.String("version", *version))
		if err := migrations.RollbackMigration(db, *version); err != nil {
			logger.Fatal("Failed to rollback migration", zap.Error(err))
		}
		logger.Info("Rollback completed successfully")

	case "status":
		showMigrationStatus(db)

	default:
		logger.Fatal("Unknown action", zap.String("action", *action))
	}
}

func showHelp() {
	fmt.Println("Trace Service Migration Tool")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  migrate [flags]")
	fmt.Println("")
	fmt.Println("Flags:")
	fmt.Println("  -config string")
	fmt.Println("        Path to config file (default \"configs/config.yaml\")")
	fmt.Println("  -action string")
	fmt.Println("        Migration action: up, rollback, status (default \"up\")")
	fmt.Println("  -version string")
	fmt.Println("        Specific migration version for rollback")
	fmt.Println("  -help")
	fmt.Println("        Show help")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  migrate -action up")
	fmt.Println("  migrate -action rollback -version 202501150001")
	fmt.Println("  migrate -action status")
}

func showMigrationStatus(db interface{}) {
	fmt.Println("Available migrations:")
	for _, migration := range migrations.AllMigrations {
		fmt.Printf("- %s: %s\n", migration.Version, migration.Name)
	}

	// 这里可以查询数据库中已应用的迁移
	// 暂时省略具体实现
}
