package model

// CourseProgress 课程进度实体
type CourseProgress struct {
	CourseID    int64   `json:"course_id"`
	CourseName  string  `json:"course_name"`
	TeacherName string  `json:"teacher_name"`
	Progress    float64 `json:"progress"` // 进度百分比，0-100
}
