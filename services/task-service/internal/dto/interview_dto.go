package dto

import (
	"time"
)

// 面试状态枚举
type InterviewStatus string

const (
	InterviewStatusPending   InterviewStatus = "pending"   // 待确认
	InterviewStatusConfirmed InterviewStatus = "confirmed" // 已确认
	InterviewStatusCompleted InterviewStatus = "completed" // 已完成
	InterviewStatusCancelled InterviewStatus = "cancelled" // 已取消
	InterviewStatusNoShow    InterviewStatus = "no_show"   // 未出席
)

// 面试结果枚举
type InterviewResult string

const (
	InterviewResultPending InterviewResult = "pending" // 待定
	InterviewResultPassed  InterviewResult = "passed"  // 通过
	InterviewResultFailed  InterviewResult = "failed"  // 未通过
)

// 面试类型枚举
type InterviewType string

const (
	InterviewTypeOnline  InterviewType = "online"  // 线上面试
	InterviewTypeOffline InterviewType = "offline" // 线下面试
	InterviewTypePhone   InterviewType = "phone"   // 电话面试
)

// CreateInterviewRequest 创建面试请求
// @Description 创建面试的请求参数
type CreateInterviewRequest struct {
	TaskID        uint          `json:"task_id" binding:"required"`
	ApplicationID uint          `json:"application_id" binding:"required"`
	ScheduledAt   time.Time     `json:"scheduled_at" binding:"required"`
	Duration      int           `json:"duration" binding:"required,min=15,max=180"`
	Type          InterviewType `json:"type" binding:"required,oneof=online offline phone"`
	Location      string        `json:"location"`
	MeetingLink   string        `json:"meeting_link"`
	Notes         string        `json:"notes"`
}

// InterviewQueryParams 面试查询参数
type InterviewQueryParams struct {
	Role          string     `form:"role"`
	Status        string     `form:"status"`
	TaskID        *uint      `form:"task_id"`
	ApplicationID *uint      `form:"application_id"`
	StartDate     *time.Time `form:"start_date"`
	EndDate       *time.Time `form:"end_date"`
	Page          int        `form:"page" default:"1"`
	PageSize      int        `form:"page_size" default:"10"`
}

// MyInterviewQueryParams 我的面试列表查询参数
type MyInterviewQueryParams struct {
	Page          int        `form:"page" default:"1"`
	PageSize      int        `form:"page_size" default:"10"`
	Keyword       string     `form:"keyword"`
	Status        string     `form:"status"`
	ApplicationID *uint      `form:"application_id"`
	StartDate     *time.Time `form:"startDate"`
	EndDate       *time.Time `form:"endDate"`
	Sort          string     `form:"sort" default:"interview_time"`
	Order         string     `form:"order" default:"asc"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
}

// InterviewResponse 面试响应
type InterviewResponse struct {
	ID            uint                 `json:"id"`
	TaskID        uint                 `json:"task_id"`
	ApplicationID uint                 `json:"application_id"`
	InterviewerID uint                 `json:"interviewer_id"`
	IntervieweeID uint                 `json:"interviewee_id"`
	ScheduledAt   time.Time            `json:"scheduled_at"`
	Duration      int                  `json:"duration"`
	Type          InterviewType        `json:"type"`
	Status        InterviewStatus      `json:"status"`
	Location      string               `json:"location"`
	MeetingLink   string               `json:"meeting_link"`
	Notes         string               `json:"notes"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
	Task          *TaskResponse        `json:"task,omitempty"`
	Application   *ApplicationResponse `json:"application,omitempty"`
}

// InterviewListResponse 面试列表响应
type InterviewListResponse struct {
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	List     []InterviewResponse `json:"list"`
}

// UpdateInterviewRequest 更新面试请求
type UpdateInterviewRequest struct {
	ScheduledAt *time.Time     `json:"scheduled_at"`
	Duration    *int           `json:"duration"`
	Type        *InterviewType `json:"type"`
	Location    *string        `json:"location"`
	MeetingLink *string        `json:"meeting_link"`
	Notes       *string        `json:"notes"`
}

// UpdateInterviewStatusRequest 更新面试状态请求
type UpdateInterviewStatusRequest struct {
	Status InterviewStatus `json:"status" binding:"required"`
	Reason string          `json:"reason"`
}

// CancelInterviewRequest 取消面试请求
type CancelInterviewRequest struct {
	Reason string `json:"reason" binding:"required,min=10"`
}

// InterviewResultResponse 面试结果响应
type InterviewResultResponse struct {
	ID            uint                 `json:"id"`
	TaskID        uint                 `json:"task_id"`
	ApplicationID uint                 `json:"application_id"`
	InterviewerID uint                 `json:"interviewer_id"`
	IntervieweeID uint                 `json:"interviewee_id"`
	Status        InterviewStatus      `json:"status"`
	Result        InterviewResult      `json:"result"`
	Rating        int                  `json:"rating"`
	Feedback      string               `json:"feedback"`
	Notes         string               `json:"notes"`
	CompletedAt   time.Time            `json:"completed_at,omitempty"`
	Task          *TaskResponse        `json:"task,omitempty"`
	Application   *ApplicationResponse `json:"application,omitempty"`
}

// ContinueInterviewRequest 继续面试请求
type ContinueInterviewRequest struct {
	ApplicationID uint   `json:"application_id" binding:"required"`
	Notes         string `json:"notes"`
}

// UpdateInterviewScheduleRequest 更新面试时间请求
type UpdateInterviewScheduleRequest struct {
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
	Reason      string    `json:"reason"`
}

// CompleteInterviewRequest 完成面试请求
type CompleteInterviewRequest struct {
	Result InterviewResult `json:"result" binding:"required,oneof=passed failed pending"`
	Notes  string          `json:"notes"`
	Rating int             `json:"rating" binding:"min=1,max=5"`
}
