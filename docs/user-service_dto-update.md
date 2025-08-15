# 用户服务DTO更新记录

## 更新概述

本次更新针对 `/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/dto/request/teacher_request.go` 文件中的 `TeacherCertificationRequest` 结构体进行了扩展，使其与前端提供的 `ExtendedTeacherInfo` 接口保持一致。

## 更新内容

1. **添加缺失字段**：
   - `VerificationStatus` (`verification_status`): 教师认证状态
   - `Rating` (`rating`): 教师评分
   - `TotalStudents` (`total_students`): 学生总数
   - `TotalHours` (`total_hours`): 教学总时长
   - `Timezone` (`timezone`): 时区
   - `Availability` (`availability`): 可用时间

2. **调整字段名称**：
   - 将 `TeachingHistory` 改为 `TeachingExperiences` (`teaching_experiences`)
   - 将 `Skills` 改为 `Specialties` (`specialties`)

3. **添加结构体注释**：说明了该结构体的用途和包含的信息类别。

## 更新前后对比

### 更新前
```go
type TeacherCertificationRequest struct {
	RealName           string             `json:"real_name" binding:"required,max=50"`
	AvatarURL          string             `json:"avatar_url" binding:"omitempty,max=500"`
	Email              string             `json:"email" binding:"required,email,max=100"`
	Phone              string             `json:"phone" binding:"omitempty,max=20"`
	Education          string             `json:"education" binding:"required,max=100"`
	Major              string             `json:"major" binding:"required,max=50"`
	University         string             `json:"university" binding:"required,max=100"`
	ExperienceYears    int                `json:"experience_years" binding:"required,min=0"`
	Subjects           []string           `json:"subjects" binding:"required,min=1"`
	CertificateURLs    []string           `json:"certificate_urls" binding:"omitempty"`
	Introduction       string             `json:"introduction" binding:"required,max=500"`
	HourlyRate         float64            `json:"hourly_rate" binding:"required,min=0"`
	Location           string             `json:"location" binding:"omitempty,max=100"`
	
	// 新增丰富信息
	EducationDetails   []EducationDetail   `json:"education_details" binding:"omitempty"`
	Certificates       []Certificate       `json:"certificates" binding:"omitempty"`
	Awards             []Award             `json:"awards" binding:"omitempty"`
	TeachingHistory    []TeachingExperience `json:"teaching_history" binding:"omitempty"`
	Skills             []string            `json:"skills" binding:"omitempty"`
	Languages          []string            `json:"languages" binding:"omitempty"`
	ResearchInterests  []string            `json:"research_interests" binding:"omitempty"`
	Publications       []string            `json:"publications" binding:"omitempty"`
	LinkedIn           string              `json:"linkedin" binding:"omitempty,max=200"`
	Website            string              `json:"website" binding:"omitempty,max=200"`
	WeChat             string              `json:"wechat" binding:"omitempty,max=50"`
	TeachingPhilosophy string              `json:"teaching_philosophy" binding:"omitempty,max=1000"`
	TeachingStyle      string              `json:"teaching_style" binding:"omitempty,max=500"`
}
```

### 更新后
```go
// TeacherCertificationRequest 教师认证请求结构体
// 包含基本信息和丰富信息两部分
type TeacherCertificationRequest struct {
	RealName           string             `json:"real_name" binding:"required,max=50"`
	AvatarURL          string             `json:"avatar_url" binding:"omitempty,max=500"`
	Email              string             `json:"email" binding:"required,email,max=100"`
	Phone              string             `json:"phone" binding:"omitempty,max=20"`
	Education          string             `json:"education" binding:"required,max=100"`
	Major              string             `json:"major" binding:"required,max=50"`
	University         string             `json:"university" binding:"required,max=100"`
	ExperienceYears    int                `json:"experience_years" binding:"required,min=0"`
	Subjects           []string           `json:"subjects" binding:"required,min=1"`
	CertificateURLs    []string           `json:"certificate_urls" binding:"omitempty"`
	Introduction       string             `json:"introduction" binding:"required,max=500"`
	HourlyRate         float64            `json:"hourly_rate" binding:"required,min=0"`
	Location           string             `json:"location" binding:"omitempty,max=100"`
	VerificationStatus string             `json:"verification_status" binding:"omitempty,max=50"`
	Rating             float64            `json:"rating" binding:"omitempty,min=0,max=5"`
	TotalStudents      int                `json:"total_students" binding:"omitempty,min=0"`
	TotalHours         int                `json:"total_hours" binding:"omitempty,min=0"`
	Timezone           string             `json:"timezone" binding:"omitempty,max=50"`
	Availability       string             `json:"availability" binding:"omitempty,max=200"`
	
	// 新增丰富信息
	EducationDetails   []EducationDetail   `json:"education_details" binding:"omitempty"`
	Certificates       []Certificate       `json:"certificates" binding:"omitempty"`
	Awards             []Award             `json:"awards" binding:"omitempty"`
	TeachingExperiences []TeachingExperience `json:"teaching_experiences" binding:"omitempty"`
	Specialties        []string            `json:"specialties" binding:"omitempty"`
	Languages          []string            `json:"languages" binding:"omitempty"`
	ResearchInterests  []string            `json:"research_interests" binding:"omitempty"`
	Publications       []string            `json:"publications" binding:"omitempty"`
	LinkedIn           string              `json:"linkedin" binding:"omitempty,max=200"`
	Website            string              `json:"website" binding:"omitempty,max=200"`
	WeChat             string              `json:"wechat" binding:"omitempty,max=50"`
	TeachingPhilosophy string              `json:"teaching_philosophy" binding:"omitempty,max=1000"`
	TeachingStyle      string              `json:"teaching_style" binding:"omitempty,max=500"`
}
```

## 结论

本次更新使后端 `TeacherCertificationRequest` 结构体与前端 `ExtendedTeacherInfo` 接口完全匹配，确保了前后端数据传输的一致性。同时添加了清晰的注释，提高了代码的可维护性。