package migrations

import (
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/model"
	"gorm.io/gorm"
)

// CreateCollectTables 收藏服务表创建迁移
// 这个迁移文件使用internal/model中定义的结构体，避免重复定义
// 结构体包括：Collect
type CreateCollectTables struct{}

// Up 创建收藏服务相关表
func (m *CreateCollectTables) Up(db *gorm.DB) error {
	// 创建collects表
	if err := db.Migrator().CreateTable(&model.Collect{}); err != nil {
		return err
	}

	// 创建索引
	if err := db.Exec("CREATE INDEX idx_user_content ON collects(user_id, content_id, content_type)").Error; err != nil {
		return err
	}

	return nil
}

// Down 删除收藏服务相关表
func (m *CreateCollectTables) Down(db *gorm.DB) error {
	// 删除索引
	if err := db.Exec("DROP INDEX idx_user_content ON collects").Error; err != nil {
		return err
	}

	// 删除表
	if err := db.Migrator().DropTable(&model.Collect{}); err != nil {
		return err
	}

	return nil
}