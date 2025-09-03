package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

// MigrationFunc 迁移函数类型
type MigrationFunc func(*gorm.DB) error

// Migration 迁移结构
type Migration struct {
	ID       string
	Migrate  MigrationFunc
	Rollback MigrationFunc
}

// GetMigrations 获取所有迁移
func GetMigrations() []Migration {
	return []Migration{
		{
			ID:       "20250825001_create_live_service_tables",
			Migrate:  Migration20250825001_CreateLiveServiceTables,
			Rollback: Rollback20250825001_CreateLiveServiceTables,
		},
	}
}

// RunMigrations 运行所有迁移
func RunMigrations(db *gorm.DB) error {
	migrations := GetMigrations()

	for _, migration := range migrations {
		fmt.Printf("Running migration: %s\n", migration.ID)
		if err := migration.Migrate(db); err != nil {
			return fmt.Errorf("migration %s failed: %v", migration.ID, err)
		}
		fmt.Printf("Migration %s completed successfully\n", migration.ID)
	}

	return nil
}

// RollbackMigrations 回滚所有迁移
func RollbackMigrations(db *gorm.DB) error {
	migrations := GetMigrations()

	// 逆序回滚
	for i := len(migrations) - 1; i >= 0; i-- {
		migration := migrations[i]
		fmt.Printf("Rolling back migration: %s\n", migration.ID)
		if err := migration.Rollback(db); err != nil {
			return fmt.Errorf("rollback %s failed: %v", migration.ID, err)
		}
		fmt.Printf("Rollback %s completed successfully\n", migration.ID)
	}

	return nil
}
