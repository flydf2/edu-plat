package model

import (
	"time"
)

// RatingSummary 评分汇总模型
type RatingSummary struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseID  int64     `gorm:"uniqueIndex:idx_course_id" json:"course_id"`
	Average   float64   `gorm:"type:decimal(3,2);not null" json:"average"`
	Count     int       `gorm:"not null" json:"count"`
	FiveStar  int       `gorm:"default:0" json:"five_star"`
	FourStar  int       `gorm:"default:0" json:"four_star"`
	ThreeStar int       `gorm:"default:0" json:"three_star"`
	TwoStar   int       `gorm:"default:0" json:"two_star"`
	OneStar   int       `gorm:"default:0" json:"one_star"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 设置表名
func (RatingSummary) TableName() string {
	return "course_service_rating_summaries"
}
