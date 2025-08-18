package model

import (
	"time"
)

// Interview 面试模型
type Interview struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TaskID        uint      `gorm:"not null;index" json:"task_id"`
	ApplicationID uint      `gorm:"not null;index" json:"application_id"`
	TransactionID uint      `gorm:"index" json:"transaction_id"`
	InterviewerID uint      `gorm:"not null;index" json:"interviewer_id"`
	IntervieweeID uint      `gorm:"not null;index" json:"interviewee_id"`
	ScheduledAt   time.Time `gorm:"not null" json:"scheduled_at"`
	Duration      int       `gorm:"not null;default:60" json:"duration"` // 分钟
	Type          string    `gorm:"type:varchar(20);not null" json:"type"` // online, offline
	Status        string    `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`
	Result        string    `gorm:"type:varchar(20);default:'pending'" json:"result"`
	Location      string    `gorm:"type:varchar(255)" json:"location"`
	MeetingLink   string    `gorm:"type:varchar(255)" json:"meeting_link"`
	MeetingID     string    `gorm:"type:varchar(100)" json:"meeting_id"`
	MeetingPwd    string    `gorm:"type:varchar(50)" json:"meeting_pwd"`
	Platform      string    `gorm:"type:varchar(20)" json:"platform"`
	Notes         string    `gorm:"type:text" json:"notes"`
	Rating        int       `gorm:"default:0" json:"rating"`
	Feedback      string    `gorm:"type:text" json:"feedback"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	Task        Task        `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	Application Application `gorm:"foreignKey:ApplicationID" json:"application,omitempty"`
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	Interviewer User        `gorm:"foreignKey:InterviewerID" json:"interviewer,omitempty"`
	Interviewee User        `gorm:"foreignKey:IntervieweeID" json:"interviewee,omitempty"`
}

// TableName 设置表名
func (Interview) TableName() string {
	return "task_service_interviews"
}