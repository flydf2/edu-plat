package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Task 任务模型
type Task struct {
	ID                uint      `gorm:"primarykey" json:"id"`
	UserID            uint      `gorm:"index" json:"user_id"`
	TaskType          string    `gorm:"type:varchar(20);index" json:"task_type"`
	Title             string    `gorm:"type:varchar(255)" json:"title"`
	Description       string    `gorm:"type:text" json:"description"`
	Subject           string    `gorm:"type:varchar(50);index" json:"subject"`
	Grade             string    `gorm:"type:varchar(20);index" json:"grade"`
	LocationAddress   string    `gorm:"type:varchar(255)" json:"location_address"`
	LocationLatitude  float64   `gorm:"type:decimal(10,8)" json:"location_latitude"`
	LocationLongitude float64   `gorm:"type:decimal(11,8)" json:"location_longitude"`
	LocationRadius    int       `gorm:"default:5000" json:"location_radius"`
	PriceAmount       float64   `gorm:"type:decimal(10,2)" json:"price_amount"`
	PriceUnit         string    `gorm:"type:varchar(20)" json:"price_unit"`
	Status            string    `gorm:"type:varchar(20);index;default:active" json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// TableName 设置表名
func (t *Task) TableName() string {
	return "task_service_tasks"
}

// TaskTransaction 任务交易模型
type TaskTransaction struct {
	ID                        uint      `gorm:"primarykey" json:"id"`
	TaskID                    uint      `gorm:"index" json:"task_id"`
	TeacherID                 uint      `gorm:"index" json:"teacher_id"`
	StudentID                 uint      `gorm:"index" json:"student_id"`
	Status                    string    `gorm:"type:varchar(30);index;default:confirmed" json:"status"`
	InterviewRequired         bool      `gorm:"default:false" json:"interview_required"`
	InterviewID               *uint     `json:"interview_id,omitempty"`
	ScheduleStartTime         time.Time `gorm:"type:datetime" json:"schedule_start_time"`
	ScheduleEndTime           time.Time `gorm:"type:datetime" json:"schedule_end_time"`
	ScheduleLocationAddress   string    `gorm:"type:varchar(255)" json:"schedule_location_address"`
	ScheduleLocationLatitude  float64   `gorm:"type:decimal(10,8)" json:"schedule_location_latitude"`
	ScheduleLocationLongitude float64   `gorm:"type:decimal(11,8)" json:"schedule_location_longitude"`
	ScheduleLocationRadius    int       `gorm:"default:5000" json:"schedule_location_radius"`
	PriceAmount               float64   `gorm:"type:decimal(10,2)" json:"price_amount"`
	PaymentStatus             string    `gorm:"type:varchar(20);default:pending" json:"payment_status"`
	VerificationCode          *string   `gorm:"type:varchar(10)" json:"verification_code,omitempty"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

// TableName 设置表名
func (t *TaskTransaction) TableName() string {
	return "task_service_transactions"
}

func main() {
	// 连接数据库
	dsn := "root:12345678@tcp(127.0.0.1:3306)/task_service?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 为教师ID 10创建测试交易记录
	createTestTransactions(db, 10)

	fmt.Println("Test data created successfully!")
}

func createTestTransactions(db *gorm.DB, teacherID uint) {
	// 先获取现有的任务
	var tasks []Task
	if err := db.Limit(3).Find(&tasks).Error; err != nil {
		log.Printf("Failed to get tasks: %v", err)
		return
	}

	students := []uint{1, 2, 3} // 学生ID
	statuses := []string{"confirmed", "completed", "cancelled"}

	for i, task := range tasks {
		for j, studentID := range students {
			transaction := TaskTransaction{
				TaskID:                    task.ID,
				TeacherID:                 teacherID,
				StudentID:                 studentID,
				Status:                    statuses[j%len(statuses)],
				InterviewRequired:         j%2 == 0,
				ScheduleStartTime:         time.Now().Add(time.Duration(i*24) * time.Hour),
				ScheduleEndTime:           time.Now().Add(time.Duration(i*24+2) * time.Hour),
				ScheduleLocationAddress:   task.LocationAddress,
				ScheduleLocationLatitude:  task.LocationLatitude,
				ScheduleLocationLongitude: task.LocationLongitude,
				ScheduleLocationRadius:    task.LocationRadius,
				PriceAmount:               task.PriceAmount,
				PaymentStatus:             "paid",
			}

			if err := db.Create(&transaction).Error; err != nil {
				log.Printf("Failed to create transaction: %v", err)
			} else {
				log.Printf("Created transaction: task_id=%d, teacher_id=%d, student_id=%d", task.ID, teacherID, studentID)
			}
		}
	}
}
