package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

// Migration 迁移结构
type Migration struct {
	Version string
	Name    string
	Up      func(*gorm.DB) error
	Down    func(*gorm.DB) error
}

// AllMigrations 所有迁移
var AllMigrations = []Migration{
	{
		Version: "202501150001",
		Name:    "create_trace_tables",
		Up:      CreateTraceTables,
		Down:    DropTraceTables,
	},
}

// RunMigrations 执行所有迁移
func RunMigrations(db *gorm.DB) error {
	// 创建迁移记录表
	if err := createMigrationTable(db); err != nil {
		return fmt.Errorf("failed to create migration table: %w", err)
	}

	for _, migration := range AllMigrations {
		// 检查迁移是否已执行
		var count int64
		if err := db.Table("schema_migrations").Where("version = ?", migration.Version).Count(&count).Error; err != nil {
			return fmt.Errorf("failed to check migration %s: %w", migration.Version, err)
		}

		if count > 0 {
			fmt.Printf("Migration %s already applied, skipping\n", migration.Version)
			continue
		}

		// 执行迁移
		fmt.Printf("Running migration %s: %s\n", migration.Version, migration.Name)
		if err := migration.Up(db); err != nil {
			return fmt.Errorf("failed to run migration %s: %w", migration.Version, err)
		}

		// 记录迁移
		if err := recordMigration(db, migration.Version); err != nil {
			return fmt.Errorf("failed to record migration %s: %w", migration.Version, err)
		}

		fmt.Printf("Migration %s completed successfully\n", migration.Version)
	}

	return nil
}

// RollbackMigration 回滚指定迁移
func RollbackMigration(db *gorm.DB, version string) error {
	// 查找迁移
	var migration *Migration
	for _, m := range AllMigrations {
		if m.Version == version {
			migration = &m
			break
		}
	}

	if migration == nil {
		return fmt.Errorf("migration %s not found", version)
	}

	// 检查迁移是否已执行
	var count int64
	if err := db.Table("schema_migrations").Where("version = ?", version).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check migration %s: %w", version, err)
	}

	if count == 0 {
		return fmt.Errorf("migration %s not applied", version)
	}

	// 执行回滚
	fmt.Printf("Rolling back migration %s: %s\n", version, migration.Name)
	if err := migration.Down(db); err != nil {
		return fmt.Errorf("failed to rollback migration %s: %w", version, err)
	}

	// 删除迁移记录
	if err := removeMigrationRecord(db, version); err != nil {
		return fmt.Errorf("failed to remove migration record %s: %w", version, err)
	}

	fmt.Printf("Migration %s rolled back successfully\n", version)
	return nil
}

// createMigrationTable 创建迁移记录表
func createMigrationTable(db *gorm.DB) error {
	sql := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	return db.Exec(sql).Error
}

// recordMigration 记录迁移
func recordMigration(db *gorm.DB, version string) error {
	sql := "INSERT INTO schema_migrations (version) VALUES (?)"
	return db.Exec(sql, version).Error
}

// removeMigrationRecord 删除迁移记录
func removeMigrationRecord(db *gorm.DB, version string) error {
	sql := "DELETE FROM schema_migrations WHERE version = ?"
	return db.Exec(sql, version).Error
}
