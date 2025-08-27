package migrations

import (
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"gorm.io/gorm"
)

// Migration20250825001_CreateLiveServiceTables 创建直播服务相关表
func Migration20250825001_CreateLiveServiceTables(db *gorm.DB) error {
	// 自动迁移数据库表
	return db.AutoMigrate(
		&model.User{},
		&model.LiveRoom{},
		&model.LiveViewer{},
		&model.LiveChat{},
		&model.LiveStats{},
	)
}

// Rollback20250825001_CreateLiveServiceTables 回滚创建直播服务相关表
func Rollback20250825001_CreateLiveServiceTables(db *gorm.DB) error {
	// 删除表（注意顺序，先删除有外键依赖的表）
	if err := db.Migrator().DropTable(&model.LiveStats{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&model.LiveChat{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&model.LiveViewer{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&model.LiveRoom{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&model.User{}); err != nil {
		return err
	}
	return nil
}
