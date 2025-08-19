package migrations

import (
	"gorm.io/gorm"
)

// CreateFileTables 文件表迁移
type CreateFileTables struct{}

// Up 创建文件相关表
func (m *CreateFileTables) Up(db *gorm.DB) error {
	// 这里可以添加文件服务相关的表结构
	// 由于消息服务替代了文件服务，这里可以留空或添加必要的表
	return nil
}

// Down 删除文件相关表
func (m *CreateFileTables) Down(db *gorm.DB) error {
	// 回滚文件相关表
	return nil
}