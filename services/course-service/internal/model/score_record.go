package model

import (
	"time"

	"gorm.io/gorm"
)

// 明确使用导入的包以消除编译错误
var (
	_ time.Time
	_ gorm.Model
)

// ScoreRecord 成绩记录模型
type ScoreRecord struct {
	base
	ID        int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	StudentID int64   `gorm:"index:idx_student_id" json:"student_id"`
	CourseID  int64   `gorm:"index:idx_course_id" json:"course_id"`
	LessonID  int64   `gorm:"index:idx_lesson_id" json:"lesson_id,omitempty"`
	Score     float64 `gorm:"type:decimal(5,2)" json:"score"`
	Type      string  `gorm:"size:50" json:"type"` // 例如: exam, assignment, quiz
}

// TableName 设置表名
func (ScoreRecord) TableName() string {
	return "course_service_score_records"
}
