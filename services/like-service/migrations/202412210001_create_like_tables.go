package migrations

import (
	"github.com/edt-platform/service-edt-plat/services/like-service/internal/model"
	"gorm.io/gorm"
)

// CreateLikeTables 点赞表迁移
type CreateLikeTables struct{}

// Up 创建点赞表
func (m *CreateLikeTables) Up(db *gorm.DB) error {
	// 创建点赞表
	if err := db.AutoMigrate(&model.Like{}); err != nil {
		return err
	}

	// 添加复合索引，提高查询效率
	if err := db.Exec("CREATE INDEX idx_user_target ON likes(user_id, target_id, target_type)").Error; err != nil {
		return err
	}

	return nil
}

// Down 删除点赞表
func (m *CreateLikeTables) Down(db *gorm.DB) error {
	// 删除点赞表
	if err := db.Migrator().DropTable(&model.Like{}); err != nil {
		return err
	}

	return nil
}