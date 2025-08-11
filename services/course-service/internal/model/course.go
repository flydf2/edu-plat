package model

import (
	"time"

	"gorm.io/gorm"
)

// Course 课程模型
type Course struct {
	ID            int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Title         string         `gorm:"size:255;not null" json:"title"`
	Description   string         `gorm:"type:text" json:"description"`
	CoverImage    string         `gorm:"size:255" json:"cover_image"`
	Price         float64        `gorm:"type:decimal(10,2)" json:"price"`
	OriginalPrice float64        `gorm:"type:decimal(10,2)" json:"original_price"`
	CategoryID    int64          `gorm:"index:idx_category_id" json:"category_id"`
	TeacherID     int64          `gorm:"index:idx_teacher_id" json:"teacher_id"`
	Level         string         `gorm:"size:50" json:"level"` // 初级、中级、高级
	Duration      int            `json:"duration"`             // 课程总时长(分钟)
	Status        string         `gorm:"type:enum('draft','published','archived')" json:"status"`
	StartDate     time.Time      `gorm:"index:idx_start_date" json:"start_date"` // 课程开始时间
	EndDate       time.Time      `gorm:"index:idx_end_date" json:"end_date"`     // 课程结束时间
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// Chapter 章节模型
type Chapter struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseID    int64          `gorm:"index:idx_course_id" json:"course_id"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	SortOrder   int            `gorm:"index:idx_sort_order" json:"sort_order"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	Lessons     []*Lesson      `gorm:"foreignKey:ChapterID" json:"lessons,omitempty"`
}

// Lesson 课时模型
type Lesson struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ChapterID   int64          `gorm:"index:idx_chapter_id" json:"chapter_id"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	VideoURL    string         `gorm:"size:255" json:"video_url"`
	Duration    int            `json:"duration"` // 课时时长(秒)
	SortOrder   int            `gorm:"index:idx_sort_order" json:"sort_order"`
	IsFree      bool           `gorm:"default:false" json:"is_free"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// Enrollment 学员报名模型
type Enrollment struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64          `gorm:"index:idx_user_id" json:"user_id"`
	CourseID  int64          `gorm:"index:idx_course_id" json:"course_id"`
	OrderID   int64          `gorm:"index:idx_order_id" json:"order_id"`
	Status    string         `gorm:"type:enum('active','expired','refunded')" json:"status"`
	ExpiresAt time.Time      `gorm:"index:idx_expires_at" json:"expires_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	Course    Course         `gorm:"foreignKey:CourseID;references:ID" json:"course"`
}

// TableName 设置表名
func (Course) TableName() string {
	return "courses"
}

// TableName 设置表名
func (Chapter) TableName() string {
	return "chapters"
}

// TableName 设置表名
func (Lesson) TableName() string {
	return "lessons"
}

// TableName 设置表名
func (Enrollment) TableName() string {
	return "enrollments"
}
