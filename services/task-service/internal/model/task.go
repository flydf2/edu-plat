package model

import (
	"time"

	"gorm.io/gorm"
)

// Task 任务模型
type Task struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	UserID          uint           `gorm:"index" json:"user_id"`
	TaskType        string         `gorm:"type:varchar(20);index" json:"task_type"` // tutoring_request, teaching_offer
	Title           string         `gorm:"type:varchar(255)" json:"title"`
	Description     string         `gorm:"type:text" json:"description"`
	Subject         string         `gorm:"type:varchar(50);index" json:"subject"`
	Grade           string         `gorm:"type:varchar(20);index" json:"grade"`
	Location        Location       `gorm:"embedded;embeddedPrefix:location_" json:"location"`
	Schedule        Schedule       `gorm:"embedded;embeddedPrefix:schedule_" json:"schedule"`
	Price           Price          `gorm:"embedded;embeddedPrefix:price_" json:"price"`
	StudentCount    int            `gorm:"default:1" json:"student_count"`
	Requirements    string         `gorm:"type:text" json:"requirements"`
	Status          string         `gorm:"type:varchar(20);index;default:active" json:"status"` // active, paused, completed, cancelled
	ApplicationsCount int          `gorm:"default:0" json:"applications_count"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	
	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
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
	StartDate     time.Time `gorm:"type:date" json:"start_date"`
	EndDate       time.Time `gorm:"type:date" json:"end_date"`
	Duration      int       `gorm:"type:int" json:"duration"` // 分钟
	Frequency     string    `gorm:"type:varchar(20)" json:"frequency"` // weekly, daily, monthly
	PreferredTimes string   `gorm:"type:varchar(500)" json:"preferred_times"` // JSON数组
}

// Price 价格嵌入结构
type Price struct {
	Amount float64 `gorm:"type:decimal(10,2)" json:"amount"`
	Unit   string  `gorm:"type:varchar(20)" json:"unit"` // per_hour, per_session, total
}

// Application 申请模型
type Application struct {
	ID               uint           `gorm:"primarykey" json:"id"`
	TaskID           uint           `gorm:"index" json:"task_id"`
	ApplicantID      uint           `gorm:"index" json:"applicant_id"`
	ApplicantType    string         `gorm:"type:varchar(20)" json:"applicant_type"` // teacher, student
	Message          string         `gorm:"type:text" json:"message"`
	PriceOffer       *float64       `gorm:"type:decimal(10,2)" json:"price_offer,omitempty"`
	Status           string         `gorm:"type:varchar(20);index;default:pending" json:"status"` // pending, accepted, rejected, cancelled
	ContactCount     int            `gorm:"default:0" json:"contact_count"`
	MaxContactCount  int            `gorm:"default:3" json:"max_contact_count"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	
	// 关联
	Task      Task `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	Applicant User `gorm:"foreignKey:ApplicantID" json:"applicant,omitempty"`
}

// TaskTransaction 任务交易嵌入模型
type TaskTransaction struct {
	ID               uint           `gorm:"primarykey" json:"id"`
	TaskID           uint           `gorm:"index" json:"task_id"`
	TeacherID        uint           `gorm:"index" json:"teacher_id"`
	StudentID        uint           `gorm:"index" json:"student_id"`
	Status           string         `gorm:"type:varchar(30);index;default:confirmed" json:"status"`
	InterviewRequired bool          `gorm:"default:false" json:"interview_required"`
	InterviewID      *uint         `json:"interview_id,omitempty"`
	Schedule         ScheduleInfo  `gorm:"embedded;embeddedPrefix:schedule_" json:"schedule"`
	Price            PriceInfo     `gorm:"embedded;embeddedPrefix:price_" json:"price"`
	VerificationCode *string       `gorm:"type:varchar(10)" json:"verification_code,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	
	// 关联
	Task    Task     `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	Teacher User     `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Student User     `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	CheckinRecords []CheckinRecord `gorm:"foreignKey:TransactionID" json:"checkin_records,omitempty"`
}

// ScheduleInfo 交易时间安排嵌入结构
type ScheduleInfo struct {
	StartTime time.Time `gorm:"type:datetime" json:"start_time"`
	EndTime   time.Time `gorm:"type:datetime" json:"end_time"`
	Location  Location  `gorm:"embedded;embeddedPrefix:location_" json:"location"`
}

// PriceInfo 交易价格嵌入结构
type PriceInfo struct {
	Amount       float64 `gorm:"type:decimal(10,2)" json:"amount"`
	PaymentStatus string  `gorm:"type:varchar(20);default:pending" json:"payment_status"` // pending, paid, refunded
}

// TaskCheckinRecord 任务签到记录嵌入模型
type TaskCheckinRecord struct {
	ID             uint           `gorm:"primarykey" json:"id"`
	TransactionID  uint           `gorm:"index" json:"transaction_id"`
	UserID         uint           `gorm:"index" json:"user_id"`
	UserType       string         `gorm:"type:varchar(20)" json:"user_type"` // teacher, student
	CheckinTime    time.Time      `gorm:"type:datetime" json:"checkin_time"`
	Location       TaskLocation   `gorm:"embedded;embeddedPrefix:location_" json:"location"`
	Status         string         `gorm:"type:varchar(20);default:success" json:"status"` // success, failed
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	
	// 关联
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	User        User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// User 用户模型（简化版，实际应该引用用户服务）
type User struct {
	ID       uint   `gorm:"primarykey" json:"id"`
	Username string `gorm:"type:varchar(50)" json:"username"`
	Email    string `gorm:"type:varchar(100)" json:"email"`
	Phone    string `gorm:"type:varchar(20)" json:"phone"`
	Avatar   string `gorm:"type:varchar(255)" json:"avatar"`
	Role     string `gorm:"type:varchar(20)" json:"role"` // student, teacher, admin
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

func (u *User) TableName() string {
	return "users"
}