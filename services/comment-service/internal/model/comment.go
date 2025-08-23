package model

import (
	"time"

	"gorm.io/gorm"
)

// Comment 评论模型
type Comment struct {
	ID         int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ObjectType string         `gorm:"index:idx_object_type_id;not null;default:'course'" json:"object_type"` // 对象类型：course, news, article等
	ObjectID   int64          `gorm:"index:idx_object_type_id;not null" json:"object_id"`                    // 对象ID
	CourseID   int64          `gorm:"index:idx_course_id" json:"course_id,omitempty"`                        // 课程ID（向后兼容）
	UserID     int64          `gorm:"index:idx_user_id" json:"user_id"`
	ParentID   int64          `gorm:"index:idx_parent_id" json:"parent_id"` // 父评论ID，0表示主评论
	Depth      int            `gorm:"not null;default:0" json:"depth"`      // 评论深度，0表示主评论，最大为2（三级评论）
	Content    string         `gorm:"type:text;not null" json:"content"`
	Rating     float64        `gorm:"type:decimal(3,2);not null;check:rating >= 0 AND rating <= 5" json:"rating"` // 0-5分
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 子评论
	Replies []*Comment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

// RatingSummary 评分汇总模型
type RatingSummary struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ObjectType string    `gorm:"uniqueIndex:idx_object_type_id;not null;default:'course'" json:"object_type"` // 对象类型
	ObjectID   int64     `gorm:"uniqueIndex:idx_object_type_id;not null" json:"object_id"`                    // 对象ID
	CourseID   int64     `gorm:"uniqueIndex:idx_course_id" json:"course_id,omitempty"`                        // 课程ID（向后兼容）
	Average    float64   `gorm:"type:decimal(3,2)" json:"average"`                                            // 平均评分
	Count      int       `json:"count"`                                                                       // 评分总数
	FiveStar   int       `json:"five_star"`                                                                   // 5星数量
	FourStar   int       `json:"four_star"`                                                                   // 4星数量
	ThreeStar  int       `json:"three_star"`                                                                  // 3星数量
	TwoStar    int       `json:"two_star"`                                                                    // 2星数量
	OneStar    int       `json:"one_star"`                                                                    // 1星数量
	UpdatedAt  time.Time `json:"updated_at"`
}

// TableName 设置表名
func (Comment) TableName() string {
	return "comment_service_comments"
}

// TableName 设置表名
func (RatingSummary) TableName() string {
	return "comment_service_rating_summaries"
}
