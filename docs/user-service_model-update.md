# 用户服务模型更新记录

## 更新概述

本次更新针对 `/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/model/teacher_profile.go` 文件中的 `TeacherProfile` 结构体进行了扩展，并同步更新了 `user_db.teacher_profiles` 数据表结构，使其与前端提供的 `ExtendedTeacherInfo` 接口保持一致。

## 更新内容

### 1. 模型结构体更新

在 `TeacherProfile` 结构体中添加了以下字段：
- `Timezone` (`timezone`): 时区，类型为字符串，最大长度50
- `Availability` (`availability`): 可用时间，类型为字符串，最大长度200

调整了以下字段名称：
- 将 `TeachingHistory` 改为 `TeachingExperiences` (`teaching_experiences`)
- 将 `Skills` 改为 `Specialties` (`specialties`)

### 2. 数据库表结构更新

执行了以下 SQL 语句来同步表结构：
```sql
ALTER TABLE user_db.teacher_profiles 
ADD COLUMN timezone VARCHAR(50), 
ADD COLUMN availability VARCHAR(200), 
CHANGE COLUMN teaching_history teaching_experiences JSON, 
CHANGE COLUMN skills specialties JSON;
```

## 更新前后对比

### 更新前的结构体
```go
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

	// 新增丰富信息
	EducationDetails   EducationDetails `gorm:"type:json" json:"education_details"`
	Certificates       Certificates     `gorm:"type:json" json:"certificates"`
	Awards             Awards           `gorm:"type:json" json:"awards"`
	TeachingHistory    TeachingHistory  `gorm:"type:json" json:"teaching_history"`
	Skills             JSONArray        `gorm:"type:json" json:"skills"`
	Languages          JSONArray        `gorm:"type:json" json:"languages"`
	ResearchInterests  JSONArray        `gorm:"type:json" json:"research_interests"`
	Publications       JSONArray        `gorm:"type:json" json:"publications"`
	LinkedIn           string           `gorm:"size:200" json:"linkedin"`
	Website            string           `gorm:"size:200" json:"website"`
	WeChat             string           `gorm:"size:50" json:"wechat"`
	TeachingPhilosophy string           `gorm:"type:text" json:"teaching_philosophy"`
	TeachingStyle      string           `gorm:"type:text" json:"teaching_style"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

### 更新后的结构体
```go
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
	EducationDetails   EducationDetails `gorm:"type:json" json:"education_details"`
	Certificates       Certificates     `gorm:"type:json" json:"certificates"`
	Awards             Awards           `gorm:"type:json" json:"awards"`
	TeachingExperiences TeachingHistory  `gorm:"type:json" json:"teaching_experiences"`
	Specialties        JSONArray        `gorm:"type:json" json:"specialties"`
	Languages          JSONArray        `gorm:"type:json" json:"languages"`
	ResearchInterests  JSONArray        `gorm:"type:json" json:"research_interests"`
	Publications       JSONArray        `gorm:"type:json" json:"publications"`
	LinkedIn           string           `gorm:"size:200" json:"linkedin"`
	Website            string           `gorm:"size:200" json:"website"`
	WeChat             string           `gorm:"size:50" json:"wechat"`
	TeachingPhilosophy string           `gorm:"type:text" json:"teaching_philosophy"`
	TeachingStyle      string           `gorm:"type:text" json:"teaching_style"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

## 结论

本次更新使后端 `TeacherProfile` 结构体和 `user_db.teacher_profiles` 数据表与前端 `ExtendedTeacherInfo` 接口完全匹配，确保了数据模型的一致性。同时添加了详细的文档，记录了本次更新的内容和原因，提高了代码的可维护性。