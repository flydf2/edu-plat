package model

import (
	"time"
)

// LessonProgress 课时进度模型
type LessonProgress struct {
	base
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      int64     `gorm:"index:idx_user_id" json:"user_id"`
	CourseID    int64     `gorm:"index:idx_course_id" json:"course_id"`
	LessonID    int64     `gorm:"index:idx_lesson_id" json:"lesson_id"`
	Completed   bool      `gorm:"default:false" json:"completed"`             // 是否完成
	Progress    int       `gorm:"default:0" json:"progress"`                  // 进度(0-100)
	CompletedAt time.Time `gorm:"index:idx_completed_at" json:"completed_at"` // 完成时间
	StudyTime   int       `gorm:"default:0" json:"study_time"`                // 学习时长(秒)
}

// TableName 设置表名
func (LessonProgress) TableName() string {
	return "course_service_lesson_progress"
}
