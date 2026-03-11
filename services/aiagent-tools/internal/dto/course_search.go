package dto

type StudentCourseSearchRequest struct {
	NaturalLanguage string `json:"natural_language"`
	Model           string `json:"model,omitempty"`
}

type StudentCourseSearchResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type CourseSearchParams struct {
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
	CategoryID int    `json:"category_id,omitempty"`
	TeacherID  int    `json:"teacher_id,omitempty"`
	Status     string `json:"status,omitempty"`
	Keyword    string `json:"keyword,omitempty"`
}
