package model

import (
	"time"

	"gorm.io/gorm"
)

// Lesson 课时模型定义
type Lesson struct {
	ID             uint           `json:"id" gorm:"primarykey"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `json:"deletedAt" gorm:"index"`
	CourseID       uint           `json:"courseId" gorm:"column:course_id;not null;index:idx_course_id"`
	Name           string         `json:"name" gorm:"column:name;type:varchar(100);not null;index:idx_lesson_name"`
	Description    string         `json:"description" gorm:"column:description;type:text;not null;"`
	Content        string         `json:"content" gorm:"column:content;type:text"`
	Duration       int            `json:"duration" gorm:"column:duration;type:int;not null;default:0"` // 分钟
	LessonOrder    int            `json:"lessonOrder" gorm:"column:lesson_order;type:int;not null;default:0;index:idx_lesson_order"`
	VideoUrl       string         `json:"videoUrl" gorm:"column:video_url;type:varchar(255)"`
	Materials      []string       `json:"materials" gorm:"column:materials;type:json"`
	TeachingMethod string         `json:"teachingMethod" gorm:"column:teaching_method;type:varchar(20);not null;default:'in-person'"`
	Location       string         `json:"location" gorm:"column:location;type:varchar(255)"`
	StartTime      string         `json:"startTime" gorm:"column:start_time;type:datetime"`
	EndTime        string         `json:"endTime" gorm:"column:end_time;type:datetime"`
	Status         string         `json:"status" gorm:"column:status;type:varchar(20);not null;default:'draft'"`
	IsFree         bool           `json:"isFree" gorm:"column:is_free;type:bool;default:false;index:idx_is_free"`
	PreviewUrl     string         `json:"previewUrl" gorm:"column:preview_url;type:varchar(255)"`
	SortWeight     int            `json:"sortWeight" gorm:"column:sort_weight;type:int;default:50;index:idx_sort_weight"`
	CreatedBy      uint           `json:"createdBy" gorm:"column:created_by;type:int"`

	// 关联字段
	CourseName     string  `json:"courseName" gorm:"-:all"`
	CompletionRate float64 `json:"completionRate" gorm:"column:completion_rate;type:decimal(5,2);default:0.00"`
	StudentCount   int     `json:"studentCount" gorm:"column:student_count;type:int;default:0"`
	ReviewCount    int     `json:"reviewCount" gorm:"column:review_count;type:int;default:0"`
}

// LessonQueryParams 课时查询参数
type LessonQueryParams struct {
	PageNum   int    `json:"pageNum" form:"pageNum"`
	PageSize  int    `json:"pageSize" form:"pageSize"`
	CourseID  uint   `json:"courseId" form:"courseId"`
	Name      string `json:"name" form:"name"`
	Status    string `json:"status" form:"status"`
	IsFree    bool   `json:"isFree" form:"isFree"`
	StartDate string `json:"startDate" form:"startDate"`
	EndDate   string `json:"endDate" form:"endDate"`
	SortBy    string `json:"sortBy" form:"sortBy"`
	SortOrder string `json:"sortOrder" form:"sortOrder"`
}

// BeforeCreate 钩子函数，在创建前设置默认值
func (l *Lesson) BeforeCreate(tx *gorm.DB) (err error) {
	if l.SortWeight == 0 {
		l.SortWeight = 50
	}
	if l.LessonOrder == 0 {
		// 默认设置为最后一个课时的顺序+1
		var maxOrder int
		tx.Model(&Lesson{}).Where("course_id = ?", l.CourseID).Select("MAX(lesson_order)").Scan(&maxOrder)
		l.LessonOrder = maxOrder + 1
	}
	return nil
}

// LessonOrderUpdate 课时顺序更新请求结构体
type LessonOrderUpdate struct {
	CourseID uint              `json:"courseId" binding:"required"`
	Lessons  []LessonOrderItem `json:"lessons" binding:"required,dive,required"`
}

// LessonOrderItem 课时顺序项
type LessonOrderItem struct {
	ID          uint `json:"id" binding:"required,min=1"`
	LessonOrder int  `json:"lessonOrder" binding:"required,min=1"`
}
