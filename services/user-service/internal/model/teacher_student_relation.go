package model

import (
	"time"
)

// TeacherStudentRelation 老师和学生的关联关系模型
type TeacherStudentRelation struct {
	ID             int64     `gorm:"primaryKey" json:"id"`
	TeacherUserID  int64     `gorm:"index" json:"teacher_user_id"`
	StudentUserID  int64     `gorm:"index" json:"student_user_id"`
	Status         string    `gorm:"size:20;default:'active'" json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TableName 设置表名
func (TeacherStudentRelation) TableName() string {
	return "user_service_teacher_student_relations"
}