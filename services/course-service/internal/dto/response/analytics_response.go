package response

// TeacherAnalyticsStats 教师分析统计数据
type TeacherAnalyticsStats struct {
	TotalStudents         int     `json:"totalStudents"`
	StudentChange         float64 `json:"studentChange"`
	AverageCompletionRate float64 `json:"averageCompletionRate"`
	CompletionChange      float64 `json:"completionChange"`
	AverageRating         float64 `json:"averageRating"`
	RatingChange          float64 `json:"ratingChange"`
	ActivityRate          float64 `json:"activityRate"`
	ActivityChange        float64 `json:"activityChange"`
}

// ProgressData 进度数据
type ProgressData struct {
	Date       string  `json:"date"`
	Completion float64 `json:"completion"`
}

// RatingData 评分数据
type RatingData struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// StudentActivity 学生活跃度
type StudentActivity struct {
	Rank       int     `json:"rank"`
	Name       string  `json:"name"`
	ID         string  `json:"id"`
	Progress   float64 `json:"progress"`
	Activity   float64 `json:"activity"`
	LastActive string  `json:"lastActive"`
}

// TeacherAnalyticsResponse 教师分析数据响应
type TeacherAnalyticsResponse struct {
	Stats           TeacherAnalyticsStats `json:"stats"`
	ProgressData    []ProgressData        `json:"progressData"`
	RatingData      []RatingData          `json:"ratingData"`
	StudentActivity []StudentActivity     `json:"studentActivity"`
}
