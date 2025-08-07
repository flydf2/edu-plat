package request

// UpdateUserRequest 更新用户信息请求
 type UpdateUserRequest struct {
	RealName  string `json:"real_name" binding:"omitempty,max=50"`
	AvatarURL string `json:"avatar_url" binding:"omitempty,url"`
	Gender    int    `json:"gender" binding:"omitempty,oneof=1 2"`
	BirthDate string `json:"birth_date" binding:"omitempty,datetime=2006-01-02"`
}

// UpdateTeacherRequest 更新教师信息请求
 type UpdateTeacherRequest struct {
	Education       string   `json:"education" binding:"omitempty,max=100"`
	Major           string   `json:"major" binding:"omitempty,max=100"`
	University      string   `json:"university" binding:"omitempty,max=100"`
	ExperienceYears int      `json:"experience_years" binding:"omitempty,min=0,max=50"`
	Subjects        []string `json:"subjects" binding:"omitempty,min=1,dive,max=50"`
	Introduction    string   `json:"introduction" binding:"omitempty,max=500"`
	HourlyRate      float64  `json:"hourly_rate" binding:"omitempty,min=0"`
	Location        string   `json:"location" binding:"omitempty,max=100"`
}