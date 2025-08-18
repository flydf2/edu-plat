package migrations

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

// Up 创建文件表
func (m *File) Up(db *gorm.DB) error {
	return db.AutoMigrate(&File{})
}

// Down 删除文件表
func (m *File) Down(db *gorm.DB) error {
	return db.Migrator().DropTable("file_service_files")
}