package model

import (
	"time"
)

// OrderItem 订单项目模型
type OrderItem struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	OrderID     int64     `gorm:"index;not null" json:"order_id"`
	CourseID    int64     `gorm:"index;not null" json:"course_id"`
	CourseName  string    `gorm:"size:255;not null" json:"course_name"`
	TeacherID   int64     `gorm:"index;not null" json:"teacher_id"`
	TeacherName string    `gorm:"size:100;not null" json:"teacher_name"`
	Price       float64   `gorm:"not null" json:"price"`
	Quantity    int       `gorm:"not null;default:1" json:"quantity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 设置表名
func (OrderItem) TableName() string {
	return "order_service_order_items"
}