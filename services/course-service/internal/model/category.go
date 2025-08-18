package model

import (
	"time"

	"gorm.io/gorm"
)

// Category 课程分类模型
type Category struct {
	base
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string         `gorm:"size:100;not null;unique" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	ParentID    int64          `gorm:"index:idx_parent_id" json:"parent_id"`
	SortOrder   int            `gorm:"index:idx_sort_order" json:"sort_order"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	// 子分类
	Children []*Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// TableName 设置表名
func (Category) TableName() string {
	return "course_service_categories"
}
