package model

import (
	"time"

	"gorm.io/gorm"
)

// Reminder 日程模型
type Reminder struct {
	ID              int64          `gorm:"primaryKey;autoIncrement"`
	Title           string         `gorm:"type:varchar(255);not null;comment:日程标题"`
	Description     string         `gorm:"type:text;comment:日程描述"`
	StartTime       time.Time      `gorm:"type:datetime;not null;comment:开始时间"`
	EndTime         time.Time      `gorm:"type:datetime;not null;comment:结束时间"`
	AllDay          bool           `gorm:"default:false;comment:是否全天事件"`
	RepeatType      string         `gorm:"type:varchar(10);default:'none';comment:重复类型:none,daily,weekly,monthly,yearly"`
	RepeatInterval  int            `gorm:"default:1;comment:重复间隔"`
	RepeatEndDate   *time.Time     `gorm:"type:date;comment:重复结束日期"`
	ReminderTime    *time.Time     `gorm:"type:datetime;comment:提醒时间"`
	ReminderType    string         `gorm:"type:varchar(10);default:'push';comment:提醒方式:none,push,email,sms"`
	Status          string         `gorm:"type:varchar(10);default:'active';comment:状态:active,completed,cancelled"`
	CreatedBy       int64          `gorm:"not null;comment:创建者ID"`
	Location        string         `gorm:"type:varchar(255);comment:地点"`
	Color           string         `gorm:"type:varchar(7);default:'#3B82F6';comment:颜色标记"`
	Priority        string         `gorm:"type:varchar(10);default:'medium';comment:优先级:low,medium,high,urgent"`
	CreatedAt       time.Time      `gorm:"autoCreateTime"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`

	// 关联关系
	Participants    []ReminderParticipant `gorm:"foreignKey:ReminderID;references:ID"`
	Attachments     []ReminderAttachment  `gorm:"foreignKey:ReminderID;references:ID"`
	Exceptions      []ReminderException   `gorm:"foreignKey:ReminderID;references:ID"`
}

// TableName 设置表名
func (Reminder) TableName() string {
	return "reminder_service_reminders"
}

// ReminderParticipant 日程参与者模型
type ReminderParticipant struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	ReminderID   int64     `gorm:"not null;index;comment:日程ID"`
	UserID       int64     `gorm:"not null;index;comment:参与者用户ID"`
	Role         string    `gorm:"type:varchar(10);default:'attendee';comment:参与角色:owner,organizer,attendee,optional"`
	Status       string    `gorm:"type:varchar(10);default:'pending';comment:参与状态:pending,accepted,declined,tentative"`
	ResponseNote string    `gorm:"type:text;comment:回复备注"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`

	// 关联关系
	Reminder Reminder `gorm:"foreignKey:ReminderID;references:ID"`
}

// TableName 设置表名
func (ReminderParticipant) TableName() string {
	return "reminder_service_reminder_participants"
}

// ReminderAttachment 日程附件模型
type ReminderAttachment struct {
	ID         int64     `gorm:"primaryKey;autoIncrement"`
	ReminderID int64     `gorm:"not null;index;comment:日程ID"`
	FileName   string    `gorm:"type:varchar(255);not null;comment:文件名"`
	FileURL    string    `gorm:"type:varchar(500);not null;comment:文件URL"`
	FileSize   int64     `gorm:"comment:文件大小(字节)"`
	FileType   string    `gorm:"type:varchar(100);comment:文件类型"`
	UploadedBy int64     `gorm:"not null;index;comment:上传者ID"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`

	// 关联关系
	Reminder Reminder `gorm:"foreignKey:ReminderID;references:ID"`
}

// TableName 设置表名
func (ReminderAttachment) TableName() string {
	return "reminder_service_reminder_attachments"
}

// ReminderException 日程例外模型
type ReminderException struct {
	ID            int64      `gorm:"primaryKey;autoIncrement"`
	ReminderID    int64      `gorm:"not null;index;comment:原始日程ID"`
	ExceptionDate time.Time  `gorm:"type:date;not null;comment:例外日期"`
	IsCancelled   bool       `gorm:"default:true;comment:是否取消"`
	NewStartTime  *time.Time `gorm:"type:datetime;comment:新的开始时间"`
	NewEndTime    *time.Time `gorm:"type:datetime;comment:新的结束时间"`
	CreatedAt     time.Time  `gorm:"autoCreateTime"`

	// 关联关系
	Reminder Reminder `gorm:"foreignKey:ReminderID;references:ID"`
}

// TableName 设置表名
func (ReminderException) TableName() string {
	return "reminder_service_reminder_exceptions"
}