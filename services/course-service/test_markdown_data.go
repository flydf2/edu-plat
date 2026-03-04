package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Course 课程模型
type Course struct {
	ID            int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Title         string    `gorm:"size:255;not null" json:"title"`
	Description   string    `gorm:"type:text" json:"description"`
	Detail        string    `gorm:"type:text" json:"detail"`
	CoverImage    string    `gorm:"size:255" json:"cover_image"`
	Price         float64   `gorm:"type:decimal(10,2)" json:"price"`
	OriginalPrice float64   `gorm:"type:decimal(10,2)" json:"original_price"`
	CategoryID    int64     `gorm:"index:idx_category_id" json:"category_id"`
	TeacherID     int64     `gorm:"index:idx_teacher_id" json:"teacher_id"`
	Level         string    `gorm:"size:50" json:"level"`
	Duration      int       `json:"duration"`
	Status        string    `gorm:"type:enum('draft','published','archived')" json:"status"`
	StartDate     time.Time `gorm:"index:idx_start_date" json:"start_date"`
	EndDate       time.Time `gorm:"index:idx_end_date" json:"end_date"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 设置表名
func (Course) TableName() string {
	return "course_service_courses"
}

// Chapter 章节模型
type Chapter struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseID    int64     `gorm:"index:idx_course_id" json:"course_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	SortOrder   int       `gorm:"index:idx_sort_order" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 设置表名
func (Chapter) TableName() string {
	return "course_service_chapters"
}

// Lesson 课时模型
type Lesson struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ChapterID   int64     `gorm:"index:idx_chapter_id" json:"chapter_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Type        string    `gorm:"type:enum('video','document','quiz','text','markdown');default:'video'" json:"type"`
	Content     string    `gorm:"type:text" json:"content"`
	Duration    int       `json:"duration"`
	SortOrder   int       `gorm:"index:idx_sort_order" json:"sort_order"`
	IsFree      bool      `gorm:"default:false" json:"is_free"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 设置表名
func (Lesson) TableName() string {
	return "course_service_lessons"
}

func main() {
	// 连接数据库
	dsn := "root:12345678@tcp(127.0.0.1:3306)/course_service?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 创建测试数据
	createTestData(db)

	fmt.Println("Test data created successfully!")
}

func createTestData(db *gorm.DB) {
	// 创建测试课程
	course := Course{
		Title:         "Markdown入门与实战",
		Description:   "学习Markdown语法和实战应用",
		Detail:        "本课程将带你从基础到高级，全面掌握Markdown语法和实际应用技巧。",
		CoverImage:    "https://example.com/markdown-course.jpg",
		Price:         99.00,
		OriginalPrice: 199.00,
		CategoryID:    1,
		TeacherID:     1,
		Level:         "初级",
		Duration:      120,
		Status:        "published",
		StartDate:     time.Now(),
		EndDate:       time.Now().AddDate(0, 3, 0),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := db.Create(&course).Error; err != nil {
		log.Printf("Failed to create course: %v", err)
		return
	}

	log.Printf("Created course: %s (ID: %d)", course.Title, course.ID)

	// 创建章节
	chapter := Chapter{
		CourseID:    course.ID,
		Title:       "第一章：Markdown基础",
		Description: "学习Markdown的基本语法",
		SortOrder:   1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := db.Create(&chapter).Error; err != nil {
		log.Printf("Failed to create chapter: %v", err)
		return
	}
	log.Printf("Created chapter: %s (ID: %d)", chapter.Title, chapter.ID)

	// 创建markdown类型课时
	lesson := Lesson{
		ChapterID:   chapter.ID,
		Title:       "1.1 Markdown简介",
		Description: "了解Markdown的基本概念和历史",
		Type:        "markdown",
		Content:     "# Markdown简介\n\nMarkdown是一种轻量级标记语言，由John Gruber在2004年创建。\n\n## 特点\n\n- 简单易用\n- 可读性强\n- 跨平台支持\n- 转换为HTML等格式\n\n## 应用场景\n\n- 博客写作\n- 文档编写\n- 代码注释\n- README文件\n",
		Duration:    15,
		SortOrder:   1,
		IsFree:      true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := db.Create(&lesson).Error; err != nil {
		log.Printf("Failed to create lesson: %v", err)
		return
	}
	log.Printf("Created lesson: %s (ID: %d, Type: %s)", lesson.Title, lesson.ID, lesson.Type)
}
