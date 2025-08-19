package model

import (
	"time"
)

// Class 课程实体
type Class struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	CourseID  int64     `gorm:"index" json:"course_id"`
	Title     string    `json:"title"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Location  string    `json:"location"`
	TeacherID int64     `gorm:"index" json:"teacher_id"`
	Status    string    `json:"status"` // scheduled, ongoing, completed, cancelled
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联关系
	Course *Course `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

// TableName 指定表名
func (c *Class) TableName() string {
	return "course_service_classes"
}
