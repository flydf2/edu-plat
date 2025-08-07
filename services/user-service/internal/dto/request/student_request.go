package request

// StudentListRequest 学生列表请求
type StudentListRequest struct {
    Page     int    `json:"page" binding:"required,min=1"`
    PageSize int    `json:"page_size" binding:"required,min=1,max=100"`
    Name     string `json:"name" binding:"omitempty,max=50"`
    Age      int    `json:"age" binding:"omitempty,min=5,max=22"`
    Grade    string `json:"grade" binding:"omitempty,max=20"`
    Subject  string `json:"subject" binding:"omitempty,max=50"`
}

// UpdateStudentProfileRequest 更新学生信息请求
type UpdateStudentProfileRequest struct {
    Name      string   `json:"name" binding:"required,max=50"`
    Age       int      `json:"age" binding:"required,min=5,max=22"`
    Grade     string   `json:"grade" binding:"required,max=20"`
    School    string   `json:"school" binding:"required,max=100"`
    LearningSubjects  []string `json:"learning_subjects" binding:"required,min=1"`
    AvatarURL string   `json:"avatar_url" binding:"omitempty,url"`
    LearningGoals       string   `json:"learning_goals" binding:"omitempty,max=500"`
}