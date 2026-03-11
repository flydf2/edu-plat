package model

import (
	"time"
)

// QuizResult 测验结果模型
type QuizResult struct {
	base
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      int64     `gorm:"index:idx_user_id" json:"user_id"`
	CourseID    int64     `gorm:"index:idx_course_id" json:"course_id"`
	LessonID    int64     `gorm:"index:idx_lesson_id" json:"lesson_id"`
	Score       int       `gorm:"default:0" json:"score"`                     // 得分
	Answers     []int     `gorm:"type:json" json:"answers"`                   // 答案数组
	SubmittedAt time.Time `gorm:"index:idx_submitted_at" json:"submitted_at"` // 提交时间
}

// TableName 设置表名
func (QuizResult) TableName() string {
	return "course_service_quiz_results"
}
