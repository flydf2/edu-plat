package migrations

import (
	"gorm.io/gorm"
)

// Migration 定义迁移接口
type Migration interface {
	Up(db *gorm.DB) error
	Down(db *gorm.DB) error
}

// AllMigrations 所有迁移脚本列表
var AllMigrations = []Migration{
	&CreateFollowTables{}, // 关注表迁移
	&CreateBlacklistTables{}, // 黑名单表迁移
}

// Up 执行所有迁移
func Up(db *gorm.DB) error {
	for _, migration := range AllMigrations {
		if err := migration.Up(db); err != nil {
			return err
		}
	}
	return nil
}

// Down 回滚所有迁移
func Down(db *gorm.DB) error {
	// 按相反顺序回滚迁移
	for i := len(AllMigrations) - 1; i >= 0; i-- {
		if err := AllMigrations[i].Down(db); err != nil {
			return err
		}
	}
	return nil
}
