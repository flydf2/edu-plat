package model

import (
	"time"

	"gorm.io/gorm"
)

// Course 课程模型定义
type Course struct {
	ID             uint           `json:"id" gorm:"primarykey"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `json:"deletedAt" gorm:"index"`
	Name           string         `json:"name" gorm:"column:name;type:varchar(100);not null;index:idx_course_name"`
	InstitutionID  uint           `json:"institutionId" gorm:"column:institution_id;not null;index:idx_institution_id"`
	Description    string         `json:"description" gorm:"column:description;type:text;not null;"`
	CoverImage     string         `json:"coverImage" gorm:"column:cover_image;type:varchar(255);not null;"`
	Images         []string       `json:"images" gorm:"column:images;type:json"`
	Price          float64        `json:"price" gorm:"column:price;type:decimal(10,2);not null;default:0.00"`
	OriginalPrice  float64        `json:"originalPrice" gorm:"column:original_price;type:decimal(10,2);default:0.00"`
	Subject        string         `json:"subject" gorm:"column:subject;type:varchar(50);not null;index:idx_subject"`
	Type           string         `json:"type" gorm:"column:type;type:varchar(20);not null;default:'offline'"`
	Duration       int            `json:"duration" gorm:"column:duration;type:int;not null;default:0"`
	LessonHours    int            `json:"lessonHours" gorm:"column:lesson_hours;type:int;not null;default:0"`
	Difficulty     string         `json:"difficulty" gorm:"column:difficulty;type:varchar(20);not null;default:'beginner'"`
	TeachingMethod string         `json:"teachingMethod" gorm:"column:teaching_method;type:varchar(20);not null;default:'in-person'"`
	Location       string         `json:"location" gorm:"column:location;type:varchar(255)"`
	StartDate      string         `json:"startDate" gorm:"column:start_date;type:date"`
	EndDate        string         `json:"endDate" gorm:"column:end_date;type:date"`
	Schedule       string         `json:"schedule" gorm:"column:schedule;type:text"`
	StudentCount   int            `json:"studentCount" gorm:"column:student_count;type:int;default:0"`
	MaxStudents    int            `json:"maxStudents" gorm:"column:max_students;type:int;not null;default:30"`
	Rating         float64        `json:"rating" gorm:"column:rating;type:decimal(3,2);default:4.0;index:idx_rating"`
	ReviewCount    int            `json:"reviewCount" gorm:"column:review_count;type:int;default:0"`
	IsHot          bool           `json:"isHot" gorm:"column:is_hot;type:bool;default:false;index:idx_is_hot"`
	IsRecommended  bool           `json:"isRecommended" gorm:"column:is_recommended;type:bool;default:false;index:idx_is_recommended"`
	Status         string         `json:"status" gorm:"column:status;type:varchar(20);not null;default:'draft'"`
	Syllabus       string         `json:"syllabus" gorm:"column:syllabus;type:text"`
	Materials      []string       `json:"materials" gorm:"column:materials;type:json"`
	RefundPolicy   string         `json:"refundPolicy" gorm:"column:refund_policy;type:text"`
	DiscountRules  string         `json:"discountRules" gorm:"column:discount_rules;type:text"`
	SortWeight     int            `json:"sortWeight" gorm:"column:sort_weight;type:int;default:50;index:idx_sort_weight"`
	TotalHours     int            `json:"totalHours" gorm:"column:total_hours;type:int;default:0"`
	// 报名人数
	EnrollmentCount int `json:"enrollmentCount" gorm:"column:enrollment_count;type:int;default:0"`

	// 关联字段
	InstitutionName string   `json:"institutionName" gorm:"-:all"`
	Tags            []string `json:"tags" gorm:"column:tags;type:json"`
}

// CourseQueryParams 课程查询参数
type CourseQueryParams struct {
	PageNum       int     `json:"pageNum" form:"pageNum"`
	PageSize      int     `json:"pageSize" form:"pageSize"`
	Name          string  `json:"name" form:"name"`
	InstitutionID uint    `json:"institutionId" form:"institutionId"`
	Type          string  `json:"type" form:"type"`
	Status        string  `json:"status" form:"status"`
	Subject       string  `json:"subject" form:"subject"`
	MinPrice      float64 `json:"minPrice" form:"minPrice"`
	MaxPrice      float64 `json:"maxPrice" form:"maxPrice"`
	StartDate     string  `json:"startDate" form:"startDate"`
	EndDate       string  `json:"endDate" form:"endDate"`
	SortBy        string  `json:"sortBy" form:"sortBy"`
	SortOrder     string  `json:"sortOrder" form:"sortOrder"`
}

// BeforeCreate 钩子函数，在创建前设置默认值
func (c *Course) BeforeCreate(tx *gorm.DB) (err error) {
	if c.Rating == 0 {
		c.Rating = 4.0
	}
	if c.SortWeight == 0 {
		c.SortWeight = 50
	}
	if c.TotalHours == 0 && c.Duration > 0 && c.LessonHours > 0 {
		c.TotalHours = c.Duration * c.LessonHours
	}
	return nil
}

// BeforeUpdate 钩子函数，在更新前更新总时长
func (c *Course) BeforeUpdate(tx *gorm.DB) (err error) {
	if c.Duration > 0 && c.LessonHours > 0 {
		c.TotalHours = c.Duration * c.LessonHours
	}
	return nil
}
