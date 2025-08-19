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
	RealName           string    `gorm:"size:50" json:"real_name"`
	AvatarURL          string    `gorm:"size:500" json:"avatar_url"`
	Email              string    `gorm:"size:100" json:"email"`
	Phone              string    `gorm:"size:20" json:"phone"`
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
	Timezone           string    `gorm:"size:50" json:"timezone"`
	Availability       string    `gorm:"size:200" json:"availability"`

	// 新增丰富信息
	EducationDetails    EducationDetails `gorm:"type:json" json:"education_details"`
	Certificates        Certificates     `gorm:"type:json" json:"certificates"`
	Awards              Awards           `gorm:"type:json" json:"awards"`
	TeachingExperiences TeachingHistory  `gorm:"type:json" json:"teaching_experiences"`
	TeachingHistory     JSONArray        `gorm:"type:json" json:"teaching_history"`
	Skills              JSONArray        `gorm:"type:json" json:"skills"`
	Specialties         JSONArray        `gorm:"type:json" json:"specialties"`
	Languages           JSONArray        `gorm:"type:json" json:"languages"`
	ResearchInterests   JSONArray        `gorm:"type:json" json:"research_interests"`
	Publications        JSONArray        `gorm:"type:json" json:"publications"`
	LinkedIn            string           `gorm:"size:200" json:"linkedin"`
	Website             string           `gorm:"size:200" json:"website"`
	WeChat              string           `gorm:"size:50" json:"wechat"`
	TeachingPhilosophy  string           `gorm:"type:text" json:"teaching_philosophy"`
	TeachingStyle       string           `gorm:"type:text" json:"teaching_style"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EducationDetail 教育背景详情
type EducationDetail struct {
	Degree         string   `json:"degree"`
	School         string   `json:"school"`
	Major          string   `json:"major"`
	GraduationYear string   `json:"graduation_year"`
	GPA            string   `json:"gpa"`
	Honors         []string `json:"honors"`
}

// EducationDetails 教育背景列表
type EducationDetails []EducationDetail

// Value 实现driver.Valuer接口
func (e EducationDetails) Value() (driver.Value, error) {
	return json.Marshal(e)
}

// Scan 实现sql.Scanner接口
func (e *EducationDetails) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, e)
}

// Certificate 证书信息
type Certificate struct {
	Name         string  `json:"name"`
	Issuer       string  `json:"issuer"`
	IssueDate    string  `json:"issue_date"`
	ExpiryDate   *string `json:"expiry_date"`
	CredentialID string  `json:"credential_id"`
}

// Certificates 证书列表
type Certificates []Certificate

// Value 实现driver.Valuer接口
func (c Certificates) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan 实现sql.Scanner接口
func (c *Certificates) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, c)
}

// Award 奖项信息
type Award struct {
	Name        string `json:"name"`
	Issuer      string `json:"issuer"`
	Year        string `json:"year"`
	Description string `json:"description"`
}

// Awards 奖项列表
type Awards []Award

// Value 实现driver.Valuer接口
func (a Awards) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Scan 实现sql.Scanner接口
func (a *Awards) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, a)
}

// TeachingExperience 教学经历
type TeachingExperience struct {
	Position     string   `json:"position"`
	Institution  string   `json:"institution"`
	Duration     string   `json:"duration"`
	Description  string   `json:"description"`
	Achievements []string `json:"achievements"`
}

// TeachingHistory 教学经历列表
type TeachingHistory []TeachingExperience

// Value 实现driver.Valuer接口
func (t TeachingHistory) Value() (driver.Value, error) {
	return json.Marshal(t)
}

// Scan 实现sql.Scanner接口
func (t *TeachingHistory) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, t)
}

// TableName 设置表名
func (TeacherProfile) TableName() string {
	return "user_service_teacher_profiles"
}
