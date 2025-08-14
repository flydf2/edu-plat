package dto

import (
	"time"
)

// CreateReminderRequest 创建日程请求
type CreateReminderRequest struct {
	Title          string    `json:"title" binding:"required"`
	Description    string    `json:"description"`
	StartTime      time.Time `json:"start_time" binding:"required"`
	EndTime        time.Time `json:"end_time" binding:"required"`
	AllDay         bool      `json:"all_day"`
	RepeatType     string    `json:"repeat_type" binding:"omitempty,oneof=none daily weekly monthly yearly"`
	RepeatInterval int       `json:"repeat_interval" binding:"omitempty,min=1"`
	RepeatEndDate  *time.Time `json:"repeat_end_date"`
	ReminderTime   *time.Time `json:"reminder_time"`
	ReminderType   string    `json:"reminder_type" binding:"omitempty,oneof=none push email sms"`
	Location       string    `json:"location"`
	Color          string    `json:"color"`
	Priority       string    `json:"priority" binding:"omitempty,oneof=low medium high urgent"`
	ParticipantIDs []int64   `json:"participant_ids"`
	Attachments    []AttachmentRequest `json:"attachments"`
}

// UpdateReminderRequest 更新日程请求
type UpdateReminderRequest struct {
	Title          *string    `json:"title"`
	Description    *string    `json:"description"`
	StartTime      *time.Time `json:"start_time"`
	EndTime        *time.Time `json:"end_time"`
	AllDay         *bool      `json:"all_day"`
	RepeatType     *string    `json:"repeat_type" binding:"omitempty,oneof=none daily weekly monthly yearly"`
	RepeatInterval *int       `json:"repeat_interval" binding:"omitempty,min=1"`
	RepeatEndDate  *time.Time `json:"repeat_end_date"`
	ReminderTime   *time.Time `json:"reminder_time"`
	ReminderType   *string    `json:"reminder_type" binding:"omitempty,oneof=none push email sms"`
	Location       *string    `json:"location"`
	Color          *string    `json:"color"`
	Priority       *string    `json:"priority" binding:"omitempty,oneof=low medium high urgent"`
	Status         *string    `json:"status" binding:"omitempty,oneof=active completed cancelled"`
}

// AttachmentRequest 附件请求
type AttachmentRequest struct {
	FileName string `json:"file_name" binding:"required"`
	FileURL  string `json:"file_url" binding:"required"`
	FileSize int64  `json:"file_size"`
	FileType string `json:"file_type"`
}

// ReminderQuery 日程查询参数
type ReminderQuery struct {
	StartTime   time.Time `form:"start_time" binding:"required"`
	EndTime     time.Time `form:"end_time" binding:"required"`
	Status      string    `form:"status" binding:"omitempty,oneof=active completed cancelled"`
	Priority    string    `form:"priority" binding:"omitempty,oneof=low medium high urgent"`
	CreatedBy   int64     `form:"created_by"`
	Participant int64     `form:"participant"`
	Page        int       `form:"page" binding:"min=1"`
	PageSize    int       `form:"page_size" binding:"min=1,max=100"`
}

// AddParticipantRequest 添加参与者请求
type AddParticipantRequest struct {
	UserID int64  `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"omitempty,oneof=owner organizer attendee optional"`
}

// UpdateParticipantRequest 更新参与者状态请求
type UpdateParticipantRequest struct {
	Status       string `json:"status" binding:"required,oneof=accepted declined tentative"`
	ResponseNote string `json:"response_note"`
}

// ReminderResponse 日程响应
type ReminderResponse struct {
	ID             int64                  `json:"id"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description"`
	StartTime      time.Time              `json:"start_time"`
	EndTime        time.Time              `json:"end_time"`
	AllDay         bool                   `json:"all_day"`
	RepeatType     string                 `json:"repeat_type"`
	RepeatInterval int                    `json:"repeat_interval"`
	RepeatEndDate  *time.Time             `json:"repeat_end_date"`
	ReminderTime   *time.Time             `json:"reminder_time"`
	ReminderType   string                 `json:"reminder_type"`
	Status         string                 `json:"status"`
	CreatedBy      int64                  `json:"created_by"`
	Location       string                 `json:"location"`
	Color          string                 `json:"color"`
	Priority       string                 `json:"priority"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	Participants   []ParticipantResponse  `json:"participants"`
	Attachments    []AttachmentResponse   `json:"attachments"`
}

// ParticipantResponse 参与者响应
type ParticipantResponse struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	ResponseNote string    `json:"response_note"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AttachmentResponse 附件响应
type AttachmentResponse struct {
	ID         int64     `json:"id"`
	FileName   string    `json:"file_name"`
	FileURL    string    `json:"file_url"`
	FileSize   int64     `json:"file_size"`
	FileType   string    `json:"file_type"`
	UploadedBy int64     `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

// ReminderListResponse 日程列表响应
type ReminderListResponse struct {
	Total int64             `json:"total"`
	List  []ReminderResponse `json:"list"`
}