package model

import (
	"time"

	"gorm.io/gorm"
)

// Task 任务模型
type Task struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	UserID            uint           `gorm:"index" json:"user_id"`
	TaskType          string         `gorm:"type:varchar(20);index" json:"task_type"`     // tutoring_request, teaching_offer
	TeachType         string         `gorm:"type:varchar(20);index" json:"teach_type"`    // one_on_one, small_group, large_lecture
	CourseType        string         `gorm:"type:varchar(20);index" json:"course_type"`   // subject_coaching, exam_preparation, interest_development, language_learning, skill_training, other
	ScheduleType      string         `gorm:"type:varchar(20);index" json:"schedule_type"` // math, science, english, history, art, music, physical_education, foreign_language, social_studies, other
	Title             string         `gorm:"type:varchar(255)" json:"title"`
	Description       string         `gorm:"type:text" json:"description"`
	Subject           string         `gorm:"type:varchar(50);index" json:"subject"`
	Grade             string         `gorm:"type:varchar(20);index" json:"grade"`
	Level             string         `gorm:"type:varchar(20);index" json:"level"`
	LocationType      string         `gorm:"type:varchar(50)" json:"location_type"` // 位置类型
	Location          TaskLocation   `gorm:"embedded;embeddedPrefix:location_" json:"location"`
	Schedule          Schedule       `gorm:"embedded;embeddedPrefix:schedule_" json:"schedule"`
	Price             Price          `gorm:"embedded;embeddedPrefix:price_" json:"price"`
	PaymentMethods    string         `gorm:"type:varchar(500)" json:"payment_methods"` // JSON数组
	StudentCount      int            `gorm:"default:1" json:"student_count"`
	Requirements      string         `gorm:"type:text" json:"requirements"`
	Objectives        string         `gorm:"type:text" json:"objectives"`
	TeachingMethods   string         `gorm:"type:text" json:"teaching_methods"`
	Commitments       string         `gorm:"type:text" json:"commitments"`
	Materials         string         `gorm:"type:varchar(500)" json:"materials"`                  // JSON数组
	Status            string         `gorm:"type:varchar(20);index;default:active" json:"status"` // active, paused, completed, cancelled
	ApplicationsCount int            `gorm:"default:0" json:"applications_count"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 注意：User关联已移除，UserID将用于通过User Service API获取用户信息
}

// TaskLocation 任务地理位置嵌入结构
type TaskLocation struct {
	Address   string  `gorm:"type:varchar(255)" json:"address"`
	Latitude  float64 `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude float64 `gorm:"type:decimal(11,8)" json:"longitude"`
	Radius    int     `gorm:"default:5000" json:"radius"` // 默认5公里
}

// Schedule 时间安排嵌入结构
type Schedule struct {
	StartDate      time.Time `gorm:"type:date" json:"start_date"`
	EndDate        time.Time `gorm:"type:date" json:"end_date"`
	Duration       int       `gorm:"type:int" json:"duration"`                 // 分钟
	Frequency      string    `gorm:"type:varchar(20)" json:"frequency"`        // weekly, daily, monthly
	PreferredTimes string    `gorm:"type:varchar(500)" json:"preferred_times"` // JSON数组
	TotalHours     int       `gorm:"type:int" json:"total_hours"`              // 预计总课时
}

// Price 价格嵌入结构
type Price struct {
	Amount float64 `gorm:"type:decimal(10,2)" json:"amount"`
	Unit   string  `gorm:"type:varchar(20)" json:"unit"` // per_hour, per_session, total
}

// Application 申请模型
type Application struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	TaskID          uint           `gorm:"index" json:"task_id"`
	ApplicantID     uint           `gorm:"index" json:"applicant_id"`
	ApplicantType   string         `gorm:"type:varchar(20)" json:"applicant_type"` // teacher, student
	Message         string         `gorm:"type:text" json:"message"`
	PriceOffer      *float64       `gorm:"type:decimal(10,2)" json:"price_offer,omitempty"`
	Status          string         `gorm:"type:varchar(20);index;default:pending" json:"status"` // pending, accepted, rejected, cancelled
	ContactCount    int            `gorm:"default:0" json:"contact_count"`
	MaxContactCount int            `gorm:"default:3" json:"max_contact_count"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	Task Task `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	// 注意：Applicant关联已移除，ApplicantID将用于通过User Service API获取用户信息
}

// TaskTransaction 任务交易嵌入模型
type TaskTransaction struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	TaskID            uint           `gorm:"index" json:"task_id"`
	TeacherID         uint           `gorm:"index" json:"teacher_id"`
	StudentID         uint           `gorm:"index" json:"student_id"`
	Status            string         `gorm:"type:varchar(30);index;default:confirmed" json:"status"`
	InterviewRequired bool           `gorm:"default:false" json:"interview_required"`
	InterviewID       *uint          `json:"interview_id,omitempty"`
	Schedule          ScheduleInfo   `gorm:"embedded;embeddedPrefix:schedule_" json:"schedule"`
	Price             PriceInfo      `gorm:"embedded;embeddedPrefix:price_" json:"price"`
	VerificationCode  *string        `gorm:"type:varchar(10)" json:"verification_code,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	Task Task `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	// 注意：Teacher关联已移除，TeacherID将用于通过User Service API获取用户信息
	// 注意：Student关联已移除，StudentID将用于通过User Service API获取用户信息
	CheckinRecords []CheckinRecord `gorm:"foreignKey:TransactionID" json:"checkin_records,omitempty"`
}

// ScheduleInfo 交易时间安排嵌入结构
type ScheduleInfo struct {
	StartTime time.Time    `gorm:"type:datetime" json:"start_time"`
	EndTime   time.Time    `gorm:"type:datetime" json:"end_time"`
	Location  TaskLocation `gorm:"embedded;embeddedPrefix:location_" json:"location"`
}

// PriceInfo 交易价格嵌入结构
type PriceInfo struct {
	Amount        float64 `gorm:"type:decimal(10,2)" json:"amount"`
	PaymentStatus string  `gorm:"type:varchar(20);default:pending" json:"payment_status"` // pending, paid, refunded
}

// TaskCheckinRecord 任务签到记录嵌入模型
type TaskCheckinRecord struct {
	ID            uint         `gorm:"primarykey" json:"id"`
	TransactionID uint         `gorm:"index" json:"transaction_id"`
	UserID        uint         `gorm:"index" json:"user_id"`
	UserType      string       `gorm:"type:varchar(20)" json:"user_type"` // teacher, student
	CheckinTime   time.Time    `gorm:"type:datetime" json:"checkin_time"`
	Location      TaskLocation `gorm:"embedded;embeddedPrefix:location_" json:"location"`
	Status        string       `gorm:"type:varchar(20);default:success" json:"status"` // success, failed
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`

	// 关联
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	// 注意：User关联已移除，UserID将用于通过User Service API获取用户信息
}

// TableName 设置表名
func (t *Task) TableName() string {
	return "task_service_tasks"
}

func (a *Application) TableName() string {
	return "task_service_applications"
}

func (t *TaskTransaction) TableName() string {
	return "task_service_transactions"
}

func (c *TaskCheckinRecord) TableName() string {
	return "task_service_checkin_records"
}

// TaskDraft 任务草稿模型
type TaskDraft struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UserID    uint           `gorm:"index" json:"user_id"`
	DraftName string         `gorm:"type:varchar(100)" json:"draft_name"`
	TaskData  string         `gorm:"type:text" json:"task_data"` // JSON格式的任务数据
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TaskTemplate 任务模板模型
type TaskTemplate struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	UserID       uint           `gorm:"index" json:"user_id"`
	TemplateName string         `gorm:"type:varchar(100)" json:"template_name"`
	TaskData     string         `gorm:"type:text" json:"task_data"` // JSON格式的任务数据
	IsPublic     bool           `gorm:"default:false" json:"is_public"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (d *TaskDraft) TableName() string {
	return "task_service_task_drafts"
}

func (t *TaskTemplate) TableName() string {
	return "task_service_task_templates"
}
