package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/edt-platform/service-edt-plat/services/reminder-service/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	conf, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 连接数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=%s&parseTime=True&loc=Local",
		conf.Database.MySQL.Username,
		conf.Database.MySQL.Password,
		conf.Database.MySQL.Host,
		conf.Database.MySQL.Port,
		conf.Database.MySQL.Charset,
	)
	
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 创建数据库
	db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", conf.Database.MySQL.Database))
	
	// 重新连接到指定数据库
	dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		conf.Database.MySQL.Username,
		conf.Database.MySQL.Password,
		conf.Database.MySQL.Host,
		conf.Database.MySQL.Port,
		conf.Database.MySQL.Database,
		conf.Database.MySQL.Charset,
	)
	
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 运行SQL迁移
	migrateSQL, err := os.ReadFile("./migrations/001_create_reminders_table.sql")
	if err != nil {
		log.Fatalf("Failed to read migration file: %v", err)
	}

	// 执行SQL语句
	statements := strings.Split(string(migrateSQL), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt != "" && !strings.HasPrefix(stmt, "--") {
			if err := db.Exec(stmt).Error; err != nil {
				log.Printf("Warning: %v", err)
			}
		}
	}

	fmt.Println("Migration completed successfully")
}
