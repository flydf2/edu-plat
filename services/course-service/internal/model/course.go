package model

import (
	"encoding/json"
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

	// 新增字段
	TargetStudents     string `gorm:"type:text" json:"target_students"`
	Requirements       string `gorm:"type:text" json:"requirements"`
	LearningObjectives string `gorm:"type:text" json:"learning_objectives"`
	Certificate        string `gorm:"size:200" json:"certificate"`

	// 这些字段不会直接映射到数据库，但用于应用层
	CourseHighlights []string `json:"course_highlights" gorm:"-:all"`
	TeachingMethods  []string `json:"teaching_methods" gorm:"-:all"`
	SupportServices  []string `json:"support_services" gorm:"-:all"`
	CareerProspects  []string `json:"career_prospects" gorm:"-:all"`

	// 这些是实际存储在数据库中的字符串字段
	CourseHighlightsStr string `gorm:"column:course_highlights;type:text"`
	TeachingMethodsStr  string `gorm:"column:teaching_methods;type:text"`
	SupportServicesStr  string `gorm:"column:support_services;type:text"`
	CareerProspectsStr  string `gorm:"column:career_prospects;type:text"`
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
	Type        string `gorm:"type:enum('video','document','quiz','text','markdown');default:'video'" json:"type"` // 课时类型：video,document,quiz,text,markdown
	DocumentURL string `gorm:"size:255" json:"document_url"`                                                       // 文档URL
	Content     string `gorm:"type:text" json:"content"`                                                           // 文本内容（markdown格式）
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
	Progress        int       `gorm:"default:0" json:"progress"`                            // 学习进度(0-100)
	CurrentLessonID *int64    `gorm:"index:idx_current_lesson_id" json:"current_lesson_id"` // 当前学习的课时ID
	LastStudyTime   time.Time `gorm:"index:idx_last_study_time" json:"last_study_time"`     // 最后学习时间

	Course Course `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

// TableName 设置表名
func (Course) TableName() string {
	return "course_service_courses"
}

// BeforeSave 在保存前转换JSON数组为字符串
func (t *Course) BeforeSave(tx *gorm.DB) (err error) {
	if t.Status == "" {
		t.Status = "draft"
	}
	if t.StartDate.IsZero() {
		t.StartDate = time.Date(1990, 1, 1, 0, 0, 0, 0, time.Local)
	}
	if t.EndDate.IsZero() {
		t.EndDate = time.Date(1990, 1, 1, 0, 0, 0, 0, time.Local)
	}

	// JSON数组转换为字符串（无论数组是否为空）
	courseHighlightsJSON, err := json.Marshal(t.CourseHighlights)
	if err != nil {
		return err
	}
	t.CourseHighlightsStr = string(courseHighlightsJSON)

	teachingMethodsJSON, err := json.Marshal(t.TeachingMethods)
	if err != nil {
		return err
	}
	t.TeachingMethodsStr = string(teachingMethodsJSON)

	supportServicesJSON, err := json.Marshal(t.SupportServices)
	if err != nil {
		return err
	}
	t.SupportServicesStr = string(supportServicesJSON)

	careerProspectsJSON, err := json.Marshal(t.CareerProspects)
	if err != nil {
		return err
	}
	t.CareerProspectsStr = string(careerProspectsJSON)

	return
}

// AfterFind 从数据库查询后将字符串转换为JSON数组
func (t *Course) AfterFind(tx *gorm.DB) (err error) {
	// 字符串转换为JSON数组
	if t.CourseHighlightsStr != "" {
		var courseHighlights []string
		err := json.Unmarshal([]byte(t.CourseHighlightsStr), &courseHighlights)
		if err != nil {
			return err
		}
		t.CourseHighlights = courseHighlights
	}

	if t.TeachingMethodsStr != "" {
		var teachingMethods []string
		err := json.Unmarshal([]byte(t.TeachingMethodsStr), &teachingMethods)
		if err != nil {
			return err
		}
		t.TeachingMethods = teachingMethods
	}

	if t.SupportServicesStr != "" {
		var supportServices []string
		err := json.Unmarshal([]byte(t.SupportServicesStr), &supportServices)
		if err != nil {
			return err
		}
		t.SupportServices = supportServices
	}

	if t.CareerProspectsStr != "" {
		var careerProspects []string
		err := json.Unmarshal([]byte(t.CareerProspectsStr), &careerProspects)
		if err != nil {
			return err
		}
		t.CareerProspects = careerProspects
	}

	return
}

// BeforeCreate 创建前处理
func (t *Course) BeforeCreate(tx *gorm.DB) (err error) {
	return t.BeforeSave(tx)
}

// BeforeUpdate 更新前处理
func (t *Course) BeforeUpdate(tx *gorm.DB) (err error) {
	return t.BeforeSave(tx)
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

// BeforeCreate 创建前处理
func (e *Enrollment) BeforeCreate(tx *gorm.DB) (err error) {
	return e.BeforeSave(tx)
}

// BeforeSave 保存前处理
func (e *Enrollment) BeforeSave(tx *gorm.DB) (err error) {
	if e.LastStudyTime.IsZero() {
		e.LastStudyTime = time.Now()
	}
	if e.Status == "" {
		e.Status = "active"
	}
	return
}
