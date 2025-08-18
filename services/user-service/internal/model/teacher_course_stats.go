package model

import "time"

// TeacherCourseStats 教师课程统计数据
type TeacherCourseStats struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	TeacherID    int64     `gorm:"index" json:"teacher_id"`
	CourseName   string    `gorm:"size:100" json:"course_name"`
	Students     int       `json:"students"`
	CompletionRate float64 `json:"completion_rate"`
	Rating       float64   `json:"rating"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 设置表名
func (TeacherCourseStats) TableName() string {
	return "user_service_teacher_course_stats"
}