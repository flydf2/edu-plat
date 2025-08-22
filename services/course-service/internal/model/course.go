package model

import (
	"time"

	"gorm.io/gorm"
)

// Course 课程模型
type Course struct {
	base
	ID            int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Title         string    `gorm:"size:255;not null" json:"title"`
	Description   string    `gorm:"type:text" json:"description"`
	Detail        string    `gorm:"type:text" json:"detail"`
	CoverImage    string    `gorm:"size:255" json:"cover_image"`
	Price         float64   `gorm:"type:decimal(10,2)" json:"price"`
	OriginalPrice float64   `gorm:"type:decimal(10,2)" json:"original_price"`
	CategoryID    int64     `gorm:"index:idx_category_id" json:"category_id"`
	TeacherID     int64     `gorm:"index:idx_teacher_id" json:"teacher_id"`
	Level         string    `gorm:"size:50" json:"level"` // 初级、中级、高级
	Duration      int       `json:"duration"`             // 课程总时长(分钟)
	Status        string    `gorm:"type:enum('draft','published','archived')" json:"status"`
	StartDate     time.Time `gorm:"index:idx_start_date" json:"start_date"` // 课程开始时间
	EndDate       time.Time `gorm:"index:idx_end_date" json:"end_date"`     // 课程结束时间

}

// Chapter 章节模型
type Chapter struct {
	base
	ID int64 `gorm:"primaryKey;autoIncrement" json:"id"`

	CourseID    int64     `gorm:"index:idx_course_id" json:"course_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	SortOrder   int       `gorm:"index:idx_sort_order" json:"sort_order"`
	Lessons     []*Lesson `gorm:"foreignKey:ChapterID" json:"lessons,omitempty"`
}

// Lesson 课时模型
type Lesson struct {
	base
	ID int64 `gorm:"primaryKey;autoIncrement" json:"id"`

	ChapterID   int64  `gorm:"index:idx_chapter_id" json:"chapter_id"`
	Title       string `gorm:"size:255;not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`
	VideoURL    string `gorm:"size:255" json:"video_url"`
	Duration    int    `json:"duration"` // 课时时长(秒)
	SortOrder   int    `gorm:"index:idx_sort_order" json:"sort_order"`
	IsFree      bool   `gorm:"default:false" json:"is_free"`
	
	// 新增字段
	Type       string `gorm:"type:enum('video','document','quiz');default:'video'" json:"type"` // 课时类型：video,document,quiz
	DocumentURL string `gorm:"size:255" json:"document_url"` // 文档URL
	Content    string `gorm:"type:text" json:"content"` // 测试内容
}

// Enrollment 学员报名模型
type Enrollment struct {
	base
	ID int64 `gorm:"primaryKey;autoIncrement" json:"id"`

	UserID    int64     `gorm:"index:idx_user_id" json:"user_id"`
	CourseID  int64     `gorm:"index:idx_course_id" json:"course_id"`
	OrderID   int64     `gorm:"index:idx_order_id" json:"order_id"`
	Status    string    `gorm:"type:enum('active','expired','refunded')" json:"status"`
	ExpiresAt time.Time `gorm:"index:idx_expires_at" json:"expires_at"`
	
	// 新增字段
	Progress         int       `gorm:"default:0" json:"progress"`                    // 学习进度(0-100)
	CurrentLessonID *int64    `gorm:"index:idx_current_lesson_id" json:"current_lesson_id"` // 当前学习的课时ID
	LastStudyTime   time.Time `gorm:"index:idx_last_study_time" json:"last_study_time"`     // 最后学习时间

	Course Course `gorm:"foreignKey:CourseID;references:ID" json:"course"`
}

// TableName 设置表名
func (Course) TableName() string {
	return "course_service_courses"
}
func (t *Course) BeforeCreate(tx *gorm.DB) (err error) {
	if t.Status == "" {
		t.Status = "draft"
	}
	if t.StartDate.IsZero() {
		t.StartDate = time.Date(1990, 1, 1, 0, 0, 0, 0, time.Local)
	}
	if t.EndDate.IsZero() {
		t.EndDate = time.Date(1990, 1, 1, 0, 0, 0, 0, time.Local)
	}
	return
}
func (t *Course) BeforeUpdate(tx *gorm.DB) (err error) {
	if t.Status == "" {
		t.Status = "draft"
	}
	if t.StartDate.IsZero() {
		t.StartDate = time.Date(1990, 1, 1, 0, 0, 0, 0, time.Local)
	}
	if t.EndDate.IsZero() {
		t.EndDate = time.Date(1990, 1, 1, 0, 0, 0, 0, time.Local)
	}
	return
}

// TableName 设置表名
func (Chapter) TableName() string {
	return "course_service_chapters"
}

// TableName 设置表名
func (Lesson) TableName() string {
	return "course_service_lessons"
}

// TableName 设置表名
func (Enrollment) TableName() string {
	return "course_service_enrollments"
}
