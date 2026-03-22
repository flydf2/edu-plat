package dto

import (
	"time"
)

// CreateTaskRequest 创建任务请求 - 严格按照前端字段
type CreateTaskRequest struct {
	// 基本信息
	Title        string `json:"title" binding:"required,min=2,max=255"`
	TaskType     string `json:"task_type" binding:"required,oneof=tutoring_request teaching_offer"`
	TeachType    string `json:"teach_type" binding:"required,oneof=one_on_one small_group large_lecture"`
	CourseType   string `json:"course_type" binding:"required,oneof=subject_coaching exam_preparation interest_development language_learning skill_training other"`
	Subject      string `json:"subject" binding:"required,min=1,max=50"`
	Level        string `json:"level,omitempty"`
	Grade        string `json:"grade" binding:"required,min=1,max=20"`
	Description  string `json:"description" binding:"required,min=10,max=2000"`
	StudentCount int    `json:"student_count" binding:"min=1,max=10"`

	// 时间安排
	ScheduleType   string           `json:"schedule_type,required" binding:"required"`
	Frequency      string           `json:"frequency" binding:"required,oneof=weekly twice_weekly thrice_weekly daily monthly once"`
	PreferredTimes []string         `json:"preferred_times" binding:"max=20"`
	Duration       int              `json:"duration" binding:"required,min=30,max=480"`
	TotalHours     int              `json:"total_hours" binding:"min=1,max=1000"`
	AvailableTime  AvailableTimeDTO `json:"available_time" binding:"required"`

	// 位置信息
	LocationType string      `json:"location_type" binding:"required"`
	Location     LocationDTO `json:"location" binding:"required"`

	// 价格信息
	PriceType      string   `json:"price_type" binding:"required"`
	Price          PriceDTO `json:"price" binding:"required"`
	PaymentMethods []string `json:"payment_methods" binding:"required"`

	// 教学信息
	Objectives      string   `json:"objectives" binding:"required"`
	TeachingMethods string   `json:"teaching_methods" binding:"required"`
	Commitments     string   `json:"commitments" binding:"required"`
	Materials       []string `json:"materials,omitempty"`

	// 其他
	Requirements string `json:"requirements" binding:"max=1000"`
}

// UpdateTaskRequest 更新任务请求 - 严格按照前端字段
type UpdateTaskRequest struct {
	// 基本信息
	Title        *string `json:"title,omitempty" binding:"omitempty,min=2,max=255"`
	TaskType     string  `json:"task_type" binding:"required,oneof=tutoring_request teaching_offer"`
	TeachType    string  `json:"teach_type" binding:"required,oneof=one_on_one small_group large_lecture"`
	CourseType   string  `json:"course_type" binding:"required,oneof=subject_coaching exam_preparation interest_development language_learning skill_training other"`
	Subject      *string `json:"subject,omitempty" binding:"omitempty,min=1,max=50"`
	Level        string  `json:"level,omitempty"`
	Grade        *string `json:"grade,omitempty" binding:"omitempty,min=1,max=20"`
	Description  *string `json:"description,omitempty" binding:"omitempty,min=10,max=2000"`
	StudentCount *int    `json:"student_count,omitempty" binding:"omitempty,min=1,max=10"`

	// 时间安排
	ScheduleType   string            `json:"schedule_type,required"`
	Frequency      *string           `json:"frequency,omitempty"`
	PreferredTimes any               `json:"preferred_times,omitempty"`
	Duration       *int              `json:"duration,omitempty"`
	TotalHours     *int              `json:"total_hours,omitempty"`
	AvailableTime  *AvailableTimeDTO `json:"available_time,omitempty"`

	// 位置信息
	LocationType *string      `json:"location_type,omitempty"`
	Location     *LocationDTO `json:"location,omitempty"`

	// 价格信息
	PriceType      *string   `json:"price_type,omitempty"`
	Price          *PriceDTO `json:"price,omitempty"`
	PaymentMethods []string  `json:"payment_methods" binding:"required"`

	// 教学信息
	Objectives      string   `json:"objectives" binding:"required"`
	TeachingMethods string   `json:"teaching_methods" binding:"required"`
	Commitments     string   `json:"commitments" binding:"required"`
	Materials       []string `json:"materials,omitempty"`

	// 其他
	Requirements *string `json:"requirements,omitempty"`
}

// UpdateTaskStatusRequest 更新任务状态请求
type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=active paused completed cancelled"`
	Reason string `json:"reason,omitempty" binding:"max=500"`
}

// TaskQuery 任务查询参数
type TaskQuery struct {
	Page       int     `form:"page" binding:"min=1"`
	PageSize   int     `form:"pageSize" binding:"min=1,max=100"`
	TaskType   string  `form:"task_type,omitempty" binding:"omitempty,oneof=tutoring_request teaching_offer"`
	TeachType  string  `form:"teach_type,omitempty" binding:"omitempty,oneof=one_on_one small_group large_lecture"`
	CourseType string  `form:"course_type,omitempty" binding:"omitempty,oneof=subject_coaching exam_preparation interest_development language_learning skill_training other"`
	Subject    string  `form:"subject,omitempty"`
	Grade      string  `form:"grade,omitempty"`
	PriceMin   float64 `form:"price_min,omitempty" binding:"min=0"`
	PriceMax   float64 `form:"price_max,omitempty" binding:"min=0"`
	Latitude   float64 `form:"lat,omitempty"`
	Longitude  float64 `form:"lng,omitempty"`
	Radius     int     `form:"radius,omitempty" binding:"min=0,max=50000"`
	Status     string  `form:"status,omitempty" binding:"omitempty,oneof=active paused completed cancelled"`
	UserID     uint    `form:"user_id,omitempty"`
	Keyword    string  `form:"keyword,omitempty" binding:"max=100"`
	SortBy     string  `form:"sort_by,omitempty" binding:"omitempty,oneof=created_at price distance"`
	SortOrder  string  `form:"sort_order,omitempty" binding:"omitempty,oneof=asc desc"`
}

// AvailableTimeDTO 可用时间DTO
type AvailableTimeDTO struct {
	StartDate time.Time `json:"start_date" binding:"required"`
	EndDate   time.Time `json:"end_date" binding:"required"`
}

// LocationDTO 地理位置DTO
type LocationDTO struct {
	Address      string  `json:"address,omitempty" binding:"max=255"`
	Latitude     float64 `json:"latitude,omitempty" binding:"min=-90,max=90"`
	Longitude    float64 `json:"longitude,omitempty" binding:"min=-180,max=180"`
	Radius       int     `json:"radius,omitempty" binding:"min=1,max=50000"`
	LocationType string  `json:"location_type,required"`
}

// ScheduleDTO 时间安排DTO
type ScheduleDTO struct {
	StartDate      time.Time `json:"start_date" binding:"required"`
	EndDate        time.Time `json:"end_date" binding:"required"`
	Duration       int       `json:"duration" binding:"required,min=30,max=480"`
	Frequency      string    `json:"frequency" binding:"required,oneof=weekly twice_weekly thrice_weekly daily monthly once flexible biweekly three_times_weekly"`
	PreferredTimes any       `json:"preferred_times" binding:"max=2000"`
	TotalHours     int       `json:"total_hours"`
}

// PriceDTO 价格DTO
type PriceDTO struct {
	Amount float64 `json:"amount" binding:"required,min=0,max=10000"`
	Unit   string  `json:"unit" binding:"required,oneof=per_hour per_session total"`
}

// TaskResponse 任务响应
type TaskResponse struct {
	ID                uint          `json:"id"`
	UserID            uint          `json:"user_id"`
	TaskType          string        `json:"task_type"`
	TeachType         string        `json:"teach_type"`
	CourseType        string        `json:"course_type"`
	ScheduleType      string        `json:"schedule_type"`
	Title             string        `json:"title"`
	Description       string        `json:"description"`
	Subject           string        `json:"subject"`
	Grade             string        `json:"grade"`
	Level             string        `json:"level"`
	Location          LocationDTO   `json:"location"`
	Schedule          ScheduleDTO   `json:"schedule"`
	Price             PriceDTO      `json:"price"`
	PaymentMethods    any           `json:"payment_methods"`
	StudentCount      int           `json:"student_count"`
	Requirements      string        `json:"requirements"`
	Objectives        string        `json:"objectives"`
	TeachingMethods   string        `json:"teaching_methods"`
	Commitments       string        `json:"commitments"`
	Materials         any           `json:"materials"`
	Status            string        `json:"status"`
	ApplicationsCount int           `json:"applications_count"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
	User              *UserResponse `json:"user,omitempty"`
}

// EligibilityResult 接单资格检查结果
type EligibilityResult struct {
	IsEligible  bool              `json:"is_eligible"`            // 是否有资格接单
	Reasons     []string          `json:"reasons"`                // 不满足资格的原因列表
	MissingInfo map[string]string `json:"missing_info,omitempty"` // 缺少的信息字段
	Score       float64           `json:"score,omitempty"`        // 匹配度评分
}

// TaskListResponse 任务列表响应
type TaskListResponse struct {
	List     []TaskResponse `json:"list"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
}

// TaskStatsResponse 任务统计响应
type TaskStatsResponse struct {
	TotalTasks           int64   `json:"total_tasks"`
	ActiveTasks          int64   `json:"active_tasks"`
	CompletedTasks       int64   `json:"completed_tasks"`
	ApplicationsReceived int64   `json:"applications_received"`
	SuccessRate          float64 `json:"success_rate"`
}

// BatchTaskActionRequest 批量任务操作请求
type BatchTaskActionRequest struct {
	TaskIDs []uint `json:"task_ids" binding:"required,min=1,max=100"`
	Action  string `json:"action" binding:"required,oneof=pause resume cancel"`
	Reason  string `json:"reason,omitempty" binding:"max=500"`
}

// SaveTaskDraftRequest 保存任务草稿请求
type SaveTaskDraftRequest struct {
	DraftName string `json:"draft_name" binding:"required,min=1,max=100"`
	TaskData  any    `json:"task_data" binding:"required"`
}

// GetTaskDraftRequest 获取任务草稿请求
type GetTaskDraftRequest struct {
	DraftID uint `json:"draft_id" binding:"required"`
}

// ListTaskDraftsRequest 获取任务草稿列表请求
type ListTaskDraftsRequest struct {
	Page     int `form:"page" binding:"min=1"`
	PageSize int `form:"pageSize" binding:"min=1,max=100"`
}

// DeleteTaskDraftRequest 删除任务草稿请求
type DeleteTaskDraftRequest struct {
	DraftID uint `json:"draft_id" binding:"required"`
}

// CopyTaskRequest 复制任务请求
type CopyTaskRequest struct {
	TaskID    uint   `json:"task_id" binding:"required"`
	NewTitle  string `json:"new_title" binding:"required,min=2,max=255"`
	NewStatus string `json:"new_status,omitempty" binding:"omitempty,oneof=active paused"`
}

// CreateTaskFromTemplateRequest 从模板创建任务请求
type CreateTaskFromTemplateRequest struct {
	TemplateID uint `json:"template_id" binding:"required"`
	TaskData   any  `json:"task_data" binding:"required"`
}

// SaveTaskTemplateRequest 保存任务模板请求
type SaveTaskTemplateRequest struct {
	TemplateName string `json:"template_name" binding:"required,min=1,max=100"`
	TaskData     any    `json:"task_data" binding:"required"`
	IsPublic     bool   `json:"is_public" binding:"omitempty"`
}

// GetTaskTemplateRequest 获取任务模板请求
type GetTaskTemplateRequest struct {
	TemplateID uint `json:"template_id" binding:"required"`
}

// ListTaskTemplatesRequest 获取任务模板列表请求
type ListTaskTemplatesRequest struct {
	Page     int   `form:"page" binding:"min=1"`
	PageSize int   `form:"pageSize" binding:"min=1,max=100"`
	IsPublic *bool `form:"is_public,omitempty"`
}

// DeleteTaskTemplateRequest 删除任务模板请求
type DeleteTaskTemplateRequest struct {
	TemplateID uint `json:"template_id" binding:"required"`
}

// TaskDraftResponse 任务草稿响应
type TaskDraftResponse struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	DraftName string    `json:"draft_name"`
	TaskData  any       `json:"task_data"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TaskDraftListResponse 任务草稿列表响应
type TaskDraftListResponse struct {
	List     []TaskDraftResponse `json:"list"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
}

// TaskTemplateResponse 任务模板响应
type TaskTemplateResponse struct {
	ID           uint      `json:"id"`
	UserID       uint      `json:"user_id"`
	TemplateName string    `json:"template_name"`
	TaskData     any       `json:"task_data"`
	IsPublic     bool      `json:"is_public"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TaskTemplateListResponse 任务模板列表响应
type TaskTemplateListResponse struct {
	List     []TaskTemplateResponse `json:"list"`
	Total    int64                  `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"pageSize"`
}

// TeacherTaskStatsRequest 教师任务统计请求
type TeacherTaskStatsRequest struct {
	TaskType   string  `form:"task_type,omitempty" binding:"omitempty,oneof=tutoring_request teaching_offer"`
	TeachType  string  `form:"teach_type,omitempty" binding:"omitempty,oneof=one_on_one small_group large_lecture"`
	CourseType string  `form:"course_type,omitempty" binding:"omitempty,oneof=subject_coaching exam_preparation interest_development language_learning skill_training other"`
	Subject    string  `form:"subject,omitempty"`
	Grade      string  `form:"grade,omitempty"`
	PriceMin   float64 `form:"price_min,omitempty" binding:"min=0"`
	PriceMax   float64 `form:"price_max,omitempty" binding:"min=0"`
	Location   string  `form:"location,omitempty"`
	Status     string  `form:"status,omitempty" binding:"omitempty,oneof=active paused completed cancelled"`
}

// TeacherTaskStats 教师任务统计响应
type TeacherTaskStats struct {
	AvailableTasks  int64 `json:"availableTasks"`
	AppliedTasks    int64 `json:"appliedTasks"`
	InProgressTasks int64 `json:"inProgressTasks"`
	CompletedTasks  int64 `json:"completedTasks"`
}

// CreateApplicationRequest 创建申请请求
type CreateApplicationRequest struct {
	TaskID     uint     `json:"task_id" binding:"required"`
	Message    string   `json:"message" binding:"required,min=10,max=1000"`
	PriceOffer *float64 `json:"price_offer,omitempty" binding:"omitempty,min=0,max=10000"`
}

// ApplicationResponse 申请响应
type ApplicationResponse struct {
	ID            uint          `json:"id"`
	TaskID        uint          `json:"task_id"`
	ApplicantID   uint          `json:"applicant_id"`
	ApplicantType string        `json:"applicant_type"`
	Message       string        `json:"message"`
	PriceOffer    *float64      `json:"price_offer,omitempty"`
	Status        string        `json:"status"`
	ContactCount  int           `json:"contact_count"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	Task          *TaskResponse `json:"task,omitempty"`
	Applicant     *UserResponse `json:"applicant,omitempty"`
}

// ApplicationListResponse 申请列表响应
type ApplicationListResponse struct {
	List     []ApplicationResponse `json:"list"`
	Total    int64                 `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"pageSize"`
}

// ApplicationQuery 申请查询参数
type ApplicationQuery struct {
	Page        int    `form:"page" binding:"min=1"`
	PageSize    int    `form:"pageSize" binding:"min=1,max=100"`
	Status      string `form:"status,omitempty" binding:"omitempty,oneof=pending accepted rejected cancelled"`
	TaskType    string `form:"task_type,omitempty" binding:"omitempty,oneof=tutoring_request teaching_offer"`
	TeachType   string `form:"teach_type,omitempty" binding:"omitempty,oneof=one_on_one small_group large_lecture"`
	CourseType  string `form:"course_type,omitempty" binding:"omitempty,oneof=subject_coaching exam_preparation interest_development language_learning skill_training other"`
	TaskID      uint   `form:"task_id,omitempty" binding:"omitempty"`
	ApplicantID uint   `form:"applicant_id,omitempty" binding:"omitempty"`
}

// HandleApplicationRequest 处理申请请求
type HandleApplicationRequest struct {
	Action  string `json:"action" binding:"required,oneof=accept reject"`
	Message string `json:"message,omitempty" binding:"max=500"`
}

// ContactApplicationRequest 联系申请人请求
type ContactApplicationRequest struct {
	Message string `json:"message" binding:"required,min=1,max=500"`
}

// UserResponse 用户响应（简化版）
type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
}
