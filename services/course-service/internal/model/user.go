package model

import (
	"time"
)

// TeacherProfile 教师档案模型
type TeacherProfile struct {
	ID                 int64     `gorm:"primaryKey;column:id" json:"id"`
	UserID             int64     `gorm:"column:user_id;not null" json:"user_id"`
	RealName           string    `gorm:"column:real_name;not null" json:"real_name"`
	AvatarURL          string    `gorm:"column:avatar_url" json:"avatar_url"`
	Subjects           string    `gorm:"column:subjects;type:json" json:"subjects"`
	Grades             string    `gorm:"column:grades;type:json" json:"grades"`
	ExperienceYears    int       `gorm:"column:experience_years;default:0" json:"experience_years"`
	University         string    `gorm:"column:university" json:"university"`
	Major              string    `gorm:"column:major" json:"major"`
	HourlyRate         int       `gorm:"column:hourly_rate;not null" json:"hourly_rate"`
	Rating             float64   `gorm:"column:rating;default:0.0" json:"rating"`
	VerificationStatus string    `gorm:"column:verification_status;default:'pending'" json:"verification_status"`
	TotalCourses       int64     `gorm:"column:total_courses;default:0" json:"total_courses"`
	TotalStudents      int64     `gorm:"column:total_students;default:0" json:"total_students"`
	TotalHours         int64     `gorm:"column:total_hours;default:0" json:"total_hours"`
	CreatedAt          time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName 返回教师档案表名
func (TeacherProfile) TableName() string {
	return "user_service_teacher_profiles"
}

// UserRepository 用户仓库接口
type UserRepository interface {
	// 获取教师档案表名
	GetTeacherProfilesTableName() string
	// 获取完整表名（包含数据库名）
	GetFullTableName(tableName string) string
}

// userRepository 用户仓库实现
type userRepository struct {
	databaseName string
}

// NewUserRepository 创建用户仓库实例
func NewUserRepository(databaseName string) UserRepository {
	return &userRepository{
		databaseName: databaseName,
	}
}

// GetTeacherProfilesTableName 获取教师档案表名
func (r *userRepository) GetTeacherProfilesTableName() string {
	return "user_service_teacher_profiles"
}

// GetFullTableName 获取完整表名（包含数据库名）
func (r *userRepository) GetFullTableName(tableName string) string {
	// if r.databaseName != "" {
	// 	return "`" + r.databaseName + "`.`" + tableName + "`"
	// }
	return tableName
}
