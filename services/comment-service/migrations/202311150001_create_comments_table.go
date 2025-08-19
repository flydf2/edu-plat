package migrations

import (
	"gorm.io/gorm"
	"time"
)

// Comment 评论模型
type Comment struct {
	ID        uint           `gorm:"primarykey"`
	CourseID  uint           `gorm:"index:idx_course_id;not null"`
	UserID    uint           `gorm:"index:idx_user_id;not null"`
	Content   string         `gorm:"type:text;not null"`
	Rating    float64        `gorm:"type:decimal(3,2);not null"`
	CreatedAt time.Time      `gorm:"index"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// RatingSummary 评分汇总模型
type RatingSummary struct {
	ID        uint      `gorm:"primarykey"`
	CourseID  uint      `gorm:"uniqueIndex:idx_course_id;not null"`
	AvgRating float64   `gorm:"type:decimal(3,2);not null"`
	Count     int       `gorm:"not null"`
	UpdatedAt time.Time `gorm:"index"`
}

// Up 创建表
func Up(db *gorm.DB) error {
	// 创建评论表
	if err := db.AutoMigrate(&Comment{}); err != nil {
		return err
	}

	// 创建评分汇总表
	if err := db.AutoMigrate(&RatingSummary{}); err != nil {
		return err
	}

	return nil
}

// Down 删除表
func Down(db *gorm.DB) error {
	// 删除评论表
	if err := db.Migrator().DropTable(&Comment{}); err != nil {
		return err
	}

	// 删除评分汇总表
	if err := db.Migrator().DropTable(&RatingSummary{}); err != nil {
		return err
	}

	return nil
}