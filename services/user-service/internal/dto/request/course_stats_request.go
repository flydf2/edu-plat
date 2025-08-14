package request

// CourseStatsRequest 课程统计请求
type CourseStatsRequest struct {
	CourseName     string  `json:"course_name" binding:"required,max=100"`
	Students       int     `json:"students" binding:"required,min=0"`
	CompletionRate float64 `json:"completion_rate" binding:"required,min=0,max=100"`
	Rating         float64 `json:"rating" binding:"required,min=0,max=5"`
}

// UpdateCourseStatsRequest 更新课程统计请求
type UpdateCourseStatsRequest struct {
	CourseName     string  `json:"course_name" binding:"omitempty,max=100"`
	Students       int     `json:"students" binding:"omitempty,min=0"`
	CompletionRate float64 `json:"completion_rate" binding:"omitempty,min=0,max=100"`
	Rating         float64 `json:"rating" binding:"omitempty,min=0,max=5"`
}