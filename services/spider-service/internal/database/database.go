package database

import (
	"fmt"
	"spider-service/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 自动迁移表结构
	if err := db.AutoMigrate(&Teacher{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

// Teacher 教师信息表
type Teacher struct {
	ID          uint   `gorm:"primarykey"`
	PlatformID  string `gorm:"uniqueIndex;not null;comment:平台ID"`
	Platform    string `gorm:"not null;comment:平台名称"`
	Name        string `gorm:"comment:姓名"`
	Gender      string `gorm:"comment:性别"`
	University  string `gorm:"comment:毕业院校"`
	Major       string `gorm:"comment:专业"`
	TeacherType string `gorm:"comment:教师类型"`
	Subjects    string `gorm:"type:text;comment:教授科目"`
	Experience  string `gorm:"type:text;comment:教学经验"`
	Salary      string `gorm:"comment:薪资要求"`
	Location    string `gorm:"comment:授课地点"`
	Description string `gorm:"type:text;comment:详细描述"`
	Contact     string `gorm:"comment:联系方式"`
	URL         string `gorm:"comment:详情页URL"`
	CreatedAt   int64  `gorm:"autoCreateTime"`
	UpdatedAt   int64  `gorm:"autoUpdateTime"`
}
