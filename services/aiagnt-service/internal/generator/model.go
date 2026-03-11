package generator

// Course 课程模型
type Course struct {
	ID                int64     `json:"id"`
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	Detail            string    `json:"detail"`
	CoverImage        string    `json:"cover_image"`
	Price             float64   `json:"price"`
	OriginalPrice     float64   `json:"original_price"`
	CategoryID        int64     `json:"category_id"`
	TeacherID         int64     `json:"teacher_id"`
	Level             string    `json:"level"`
	Duration          int       `json:"duration"`
	Status            string    `json:"status"`
	StartDate         string    `json:"start_date"`
	EndDate           string    `json:"end_date"`
	TargetStudents    string    `json:"target_students"`
	Requirements      string    `json:"requirements"`
	LearningObjectives string    `json:"learning_objectives"`
	Certificate       string    `json:"certificate"`
	CourseHighlights  []string  `json:"course_highlights"`
	TeachingMethods   []string  `json:"teaching_methods"`
	SupportServices   []string  `json:"support_services"`
	CareerProspects   []string  `json:"career_prospects"`
	Chapters          []*Chapter `json:"chapters"`
}

// Chapter 章节模型
type Chapter struct {
	ID          int64     `json:"id"`
	CourseID    int64     `json:"course_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	SortOrder   int       `json:"sort_order"`
	Lessons     []*Lesson `json:"lessons"`
}

// Lesson 课时模型
type Lesson struct {
	ID          int64  `json:"id"`
	ChapterID   int64  `json:"chapter_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	VideoURL    string `json:"video_url"`
	Duration    int    `json:"duration"`
	SortOrder   int    `json:"sort_order"`
	IsFree      bool   `json:"is_free"`
	Type        string `json:"type"`
	DocumentURL string `json:"document_url"`
	Content     string `json:"content"`
}
