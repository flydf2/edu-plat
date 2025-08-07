package request

// TeacherCertificationRequest 教师认证申请请求
type TeacherCertificationRequest struct {
	Education       string   `json:"education" binding:"required,max=100"`
	Major           string   `json:"major" binding:"required,max=50"`
	University      string   `json:"university" binding:"required,max=100"`
	ExperienceYears int      `json:"experience_years" binding:"required,min=0"`
	Subjects        []string `json:"subjects" binding:"required,min=1"`
	CertificateURLs []string `json:"certificate_urls" binding:"omitempty"`
	Introduction    string   `json:"introduction" binding:"required,max=500"`
}

// UpdateTeacherVerificationStatusRequest 更新教师认证状态请求
type UpdateTeacherVerificationStatusRequest struct {
	Status       string `json:"status" binding:"required,oneof=pending approved rejected"`
	RejectReason string `json:"reject_reason" binding:"omitempty,max=500"`
}