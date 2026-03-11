package model

import (
	"time"
)

// StudyRecord 学习记录模型
type StudyRecord struct {
	base
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"index:idx_user_id" json:"user_id"`
	CourseID   int64     `gorm:"index:idx_course_id" json:"course_id"`
	LessonID   int64     `gorm:"index:idx_lesson_id" json:"lesson_id"`
	Duration   int       `gorm:"default:0" json:"duration"`                // 学习时长(秒)
	RecordedAt time.Time `gorm:"index:idx_recorded_at" json:"recorded_at"` // 记录时间
}

// TableName 设置表名
func (StudyRecord) TableName() string {
	return "course_service_study_records"
}
