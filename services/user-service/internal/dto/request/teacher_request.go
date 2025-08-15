package request

// EducationDetail 教育背景详情
type EducationDetail struct {
	Degree         string   `json:"degree" binding:"required,max=50"`
	School         string   `json:"school" binding:"required,max=100"`
	Major          string   `json:"major" binding:"required,max=50"`
	GraduationYear string   `json:"graduation_year" binding:"required,max=10"`
	GPA            string   `json:"gpa" binding:"omitempty,max=20"`
	Honors         []string `json:"honors" binding:"omitempty"`
}

// Certificate 证书信息
type Certificate struct {
	Name         string  `json:"name" binding:"required,max=100"`
	Issuer       string  `json:"issuer" binding:"required,max=100"`
	IssueDate    string  `json:"issue_date" binding:"required,max=20"`
	ExpiryDate   *string `json:"expiry_date" binding:"omitempty,max=20"`
	CredentialID string  `json:"credential_id" binding:"omitempty,max=50"`
}

// Award 奖项信息
type Award struct {
	Name        string `json:"name" binding:"required,max=100"`
	Issuer      string `json:"issuer" binding:"required,max=100"`
	Year        string `json:"year" binding:"required,max=10"`
	Description string `json:"description" binding:"omitempty,max=500"`
}

// TeachingExperience 教学经历
type TeachingExperience struct {
	Position     string   `json:"position" binding:"required,max=100"`
	Institution  string   `json:"institution" binding:"required,max=100"`
	Duration     string   `json:"duration" binding:"required,max=50"`
	Description  string   `json:"description" binding:"omitempty,max=500"`
	Achievements []string `json:"achievements" binding:"omitempty"`
}

// TeacherCertificationRequest 教师认证申请请求
// TeacherCertificationRequest 教师认证请求结构体
// 包含基本信息和丰富信息两部分
type TeacherCertificationRequest struct {
	RealName           string   `json:"real_name" binding:"required,max=50"`
	AvatarURL          string   `json:"avatar_url" binding:"omitempty,max=500"`
	Email              string   `json:"email" binding:"required,email,max=100"`
	Phone              string   `json:"phone" binding:"omitempty,max=20"`
	Education          string   `json:"education" binding:"required,max=100"`
	Major              string   `json:"major" binding:"required,max=50"`
	University         string   `json:"university" binding:"required,max=100"`
	ExperienceYears    int      `json:"experience_years" binding:"required,min=0"`
	Subjects           []string `json:"subjects" binding:"required,min=1"`
	CertificateURLs    []string `json:"certificate_urls" binding:"omitempty"`
	Introduction       string   `json:"introduction" binding:"required,max=500"`
	HourlyRate         float64  `json:"hourly_rate" binding:"required,min=0"`
	Location           string   `json:"location" binding:"omitempty,max=100"`
	VerificationStatus string   `json:"verification_status" binding:"omitempty,max=50"`
	Rating             float64  `json:"rating" binding:"omitempty,min=0,max=5"`
	TotalStudents      int      `json:"total_students" binding:"omitempty,min=0"`
	TotalHours         int      `json:"total_hours" binding:"omitempty,min=0"`
	Timezone           string   `json:"timezone" binding:"omitempty,max=50"`
	Availability       string   `json:"availability" binding:"omitempty,max=200"`

	// 新增丰富信息
	EducationDetails    []EducationDetail    `json:"education_details" binding:"omitempty"`
	Certificates        []Certificate        `json:"certificates" binding:"omitempty"`
	Awards              []Award              `json:"awards" binding:"omitempty"`
	TeachingExperiences []TeachingExperience `json:"teaching_experiences" binding:"omitempty"`
	Specialties         []string             `json:"specialties" binding:"omitempty"`
	Languages           []string             `json:"languages" binding:"omitempty"`
	ResearchInterests   []string             `json:"research_interests" binding:"omitempty"`
	Publications        []string             `json:"publications" binding:"omitempty"`
	LinkedIn            string               `json:"linkedin" binding:"omitempty,max=200"`
	Website             string               `json:"website" binding:"omitempty,max=200"`
	WeChat              string               `json:"wechat" binding:"omitempty,max=50"`
	TeachingPhilosophy  string               `json:"teaching_philosophy" binding:"omitempty,max=1000"`
	TeachingStyle       string               `json:"teaching_style" binding:"omitempty,max=500"`
	TeachingHistory     []TeachingExperience `json:"teaching_history" binding:"omitempty"`
	Skills              []string             `json:"skills" binding:"omitempty"`
}

// UpdateTeacherRequest 更新教师信息请求
type UpdateTeacherRequest struct {
	RealName        string   `json:"real_name" binding:"omitempty,max=50"`
	AvatarURL       string   `json:"avatar_url" binding:"omitempty,max=500"`
	Email           string   `json:"email" binding:"omitempty,email,max=100"`
	Phone           string   `json:"phone" binding:"omitempty,max=20"`
	Education       string   `json:"education" binding:"omitempty,max=100"`
	Major           string   `json:"major" binding:"omitempty,max=50"`
	University      string   `json:"university" binding:"omitempty,max=100"`
	ExperienceYears int      `json:"experience_years" binding:"omitempty,min=0"`
	Subjects        []string `json:"subjects" binding:"omitempty"`
	CertificateURLs []string `json:"certificate_urls" binding:"omitempty"`
	Introduction    string   `json:"introduction" binding:"omitempty,max=500"`
	HourlyRate      float64  `json:"hourly_rate" binding:"omitempty,min=0"`
	Location        string   `json:"location" binding:"omitempty,max=100"`

	// 新增丰富信息
	EducationDetails   []EducationDetail    `json:"education_details" binding:"omitempty"`
	Certificates       []Certificate        `json:"certificates" binding:"omitempty"`
	Awards             []Award              `json:"awards" binding:"omitempty"`
	TeachingHistory    []TeachingExperience `json:"teaching_history" binding:"omitempty"`
	Skills             []string             `json:"skills" binding:"omitempty"`
	Languages          []string             `json:"languages" binding:"omitempty"`
	ResearchInterests  []string             `json:"research_interests" binding:"omitempty"`
	Publications       []string             `json:"publications" binding:"omitempty"`
	LinkedIn           string               `json:"linkedin" binding:"omitempty,max=200"`
	Website            string               `json:"website" binding:"omitempty,max=200"`
	WeChat             string               `json:"wechat" binding:"omitempty,max=50"`
	TeachingPhilosophy string               `json:"teaching_philosophy" binding:"omitempty,max=1000"`
	TeachingStyle      string               `json:"teaching_style" binding:"omitempty,max=500"`
}

// UpdateTeacherVerificationStatusRequest 更新教师认证状态请求
type UpdateTeacherVerificationStatusRequest struct {
	Status       string `json:"status" binding:"required,oneof=pending approved rejected"`
	RejectReason string `json:"reject_reason" binding:"omitempty,max=500"`
}
