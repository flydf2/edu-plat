package model

import (
	"time"
)

// Location 位置模型
type Location struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Type      string    `gorm:"type:varchar(20);not null" json:"type"` // home, teaching, public
	Name      string    `gorm:"type:varchar(100);not null" json:"name"`
	Address   string    `gorm:"type:varchar(255);not null" json:"address"`
	Latitude  float64   `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude float64   `gorm:"type:decimal(11,8);not null" json:"longitude"`
	Radius    float64   `gorm:"type:decimal(10,2);not null;default:500" json:"radius"`
	District  string    `gorm:"type:varchar(50)" json:"district"`
	City      string    `gorm:"type:varchar(50)" json:"city"`
	Province  string    `gorm:"type:varchar(50)" json:"province"`
	IsDefault bool      `gorm:"not null;default:false" json:"is_default"`
	Notes     string    `gorm:"type:text" json:"notes"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 设置表名
func (Location) TableName() string {
	return "task_service_locations"
}