package model

import (
	"time"
)

// StudentProfile 学生详情模型

type StudentProfile struct {
	ID                int64     `gorm:"primaryKey" json:"id"`
	UserID            int64     `gorm:"index" json:"user_id"`
	Grade             string    `gorm:"size:20;index" json:"grade"`
	School            string    `gorm:"size:100" json:"school"`
	LearningSubjects  JSONArray `gorm:"type:json" json:"learning_subjects"`
	LearningGoals     string    `gorm:"type:text" json:"learning_goals"`
	PreferredSchedule JSONArray `gorm:"type:json" json:"preferred_schedule"`
	Location          string    `gorm:"size:100;index" json:"location"`
	ParentContact     string    `gorm:"size:20" json:"parent_contact"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// TableName 设置表名
func (StudentProfile) TableName() string {
	return "user_service_student_profiles"
}