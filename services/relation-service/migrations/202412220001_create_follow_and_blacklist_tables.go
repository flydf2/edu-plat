package migrations

import (
	"github.com/flydf2/edu-plat/services/relation-service/internal/model"

	"gorm.io/gorm"
)

// CreateFollowTables 创建关注表迁移
type CreateFollowTables struct{}

// Up 执行迁移
func (m *CreateFollowTables) Up(db *gorm.DB) error {
	return db.AutoMigrate(&model.Follow{})
}

// Down 回滚迁移
func (m *CreateFollowTables) Down(db *gorm.DB) error {
	return db.Migrator().DropTable("relation_service_follows")
}

// CreateBlacklistTables 创建黑名单表迁移
type CreateBlacklistTables struct{}

// Up 执行迁移
func (m *CreateBlacklistTables) Up(db *gorm.DB) error {
	return db.AutoMigrate(&model.Blacklist{})
}

// Down 回滚迁移
func (m *CreateBlacklistTables) Down(db *gorm.DB) error {
	return db.Migrator().DropTable("relation_service_blacklists")
}
