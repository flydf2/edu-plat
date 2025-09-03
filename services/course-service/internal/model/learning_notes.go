package model

import (
	"time"
)

// LearningNotes 学习笔记模型
type LearningNotes struct {
	base
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"index:idx_user_id" json:"user_id"`
	CourseID  int64     `gorm:"index:idx_course_id" json:"course_id"`
	LessonID  int64     `gorm:"index:idx_lesson_id" json:"lesson_id"`
	Notes     string    `gorm:"type:text" json:"notes"`                 // 笔记内容
	CreatedAt time.Time `gorm:"index:idx_created_at" json:"created_at"` // 创建时间
	UpdatedAt time.Time `gorm:"index:idx_updated_at" json:"updated_at"` // 更新时间
}

// TableName 设置表名
func (LearningNotes) TableName() string {
	return "course_service_learning_notes"
}
