package model

import (
	"database/sql/driver" // 注意导入这个包
	"encoding/json"
	"time"
)

// JSONArray 自定义JSON数组类型

type JSONArray []string

// Value 实现driver.Valuer接口
func (j JSONArray) Value() (driver.Value, error) {
	return json.Marshal(j)
}

// Scan 实现sql.Scanner接口
func (j *JSONArray) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// TeacherProfile 教师详情模型

type TeacherProfile struct {
	ID                 int64     `gorm:"primaryKey" json:"id"`
	UserID             int64     `gorm:"index" json:"user_id"`
	Education          string    `gorm:"size:100" json:"education"`
	Major              string    `gorm:"size:50" json:"major"`
	University         string    `gorm:"size:100" json:"university"`
	ExperienceYears    int       `json:"experience_years"`
	Subjects           JSONArray `gorm:"type:json" json:"subjects"`
	CertificateURLs    JSONArray `gorm:"type:json" json:"certificate_urls"`
	Introduction       string    `gorm:"type:text" json:"introduction"`
	HourlyRate         float64   `json:"hourly_rate"`
	Location           string    `gorm:"size:100;index" json:"location"`
	VerificationStatus string    `gorm:"size:20;default:'pending'" json:"verification_status"`
	Rating             float64   `gorm:"index" json:"rating"`
	TotalStudents      int       `json:"total_students"`
	TotalHours         int       `json:"total_hours"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// TableName 设置表名
func (TeacherProfile) TableName() string {
	return "teacher_profiles"
}