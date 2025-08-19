package model

import (
	"time"

	"gorm.io/gorm"
)

// File 定义文件模型
type File struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UserID    uint           `gorm:"index:idx_user_id" json:"user_id"` // 关联用户
	FileName  string         `gorm:"size:255;not null" json:"file_name"`
	FilePath  string         `gorm:"size:1024;not null" json:"file_path"`
	FileSize  int64          `json:"file_size"`
	FileType  string         `gorm:"size:100" json:"file_type"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (f *File) TableName() string {
	return "file_service_files"
}