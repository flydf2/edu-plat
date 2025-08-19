package migrations

import (
	"gorm.io/gorm"
)

// AddDepthToCommentsTable 为评论表添加深度字段
func AddDepthToCommentsTable(tx *gorm.DB) error {
	// 添加depth字段，默认值为0
	return tx.Exec("ALTER TABLE comments ADD COLUMN depth INT NOT NULL DEFAULT 0").Error
}