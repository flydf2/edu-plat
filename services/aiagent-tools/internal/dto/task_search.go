package dto

type StudentTaskSearchRequest struct {
	NaturalLanguage string `json:"natural_language"`
	Model           string `json:"model,omitempty"`
}

type StudentTaskSearchResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type TeacherTaskSearchRequest struct {
	NaturalLanguage string `json:"natural_language"`
	Model           string `json:"model,omitempty"`
}

type TeacherTaskSearchResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type TaskSearchParams struct {
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	TaskType   string  `json:"task_type,omitempty"`
	Subject    string  `json:"subject,omitempty"`
	Grade      string  `json:"grade,omitempty"`
	PriceMin   float64 `json:"price_min,omitempty"`
	PriceMax   float64 `json:"price_max,omitempty"`
	Lat        float64 `json:"lat,omitempty"`
	Lng        float64 `json:"lng,omitempty"`
	Radius     int     `json:"radius,omitempty"`
	Status     string  `json:"status,omitempty"`
	Keyword    string  `json:"keyword,omitempty"`
}
