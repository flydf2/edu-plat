package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 加载配置
	viper.SetConfigFile("../../configs/config.yaml")
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Failed to read config file: %v\n", err)
		os.Exit(1)
	}

	// 获取数据库配置
	dbConfig := struct {
		Host     string
		Port     int
		Username string
		Password string
		Database string
		Charset  string
	}{}
	viper.UnmarshalKey("database.mysql", &dbConfig)

	// 构建DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		dbConfig.Username,
		dbConfig.Password,
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.Database,
		dbConfig.Charset,
	)

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}

	// 创建表
	if err := db.AutoMigrate(&model.ScoreRecord{}); err != nil {
		fmt.Printf("Failed to create table: %v\n", err)
		os.Exit(1)
	}

	// 添加索引
	addIndexes(db)

	// 生成测试数据
	generateTestData(db, 100)

	fmt.Println("Test data generated successfully!")
}

// 添加索引
func addIndexes(db *gorm.DB) {
	indexes := []string{
		"ALTER TABLE course_service_score_records ADD INDEX idx_student_id (student_id)",
		"ALTER TABLE course_service_score_records ADD INDEX idx_course_id (course_id)",
		"ALTER TABLE course_service_score_records ADD INDEX idx_lesson_id (lesson_id)",
		"ALTER TABLE course_service_score_records ADD INDEX idx_type (type)",
		"ALTER TABLE course_service_score_records ADD UNIQUE INDEX idx_student_course_lesson (student_id, course_id, lesson_id)",
	}

	for _, sql := range indexes {
		if err := db.Exec(sql).Error; err != nil {
			fmt.Printf("Failed to add index: %v\n", err)
		}
	}
}

// 生成测试数据
func generateTestData(db *gorm.DB, count int) {
	// 清理现有数据
	db.Where("1 = 1").Delete(&model.ScoreRecord{})

	// 准备测试数据
	var scoreRecords []model.ScoreRecord
	rand.Seed(time.Now().UnixNano())

	scoreTypes := []string{"exam", "assignment", "quiz", "project", "participation"}

	for i := 0; i < count; i++ {
		studentID := int64(rand.Intn(50) + 1)    // 1-50个学生
		courseID := int64(rand.Intn(20) + 1)     // 1-20门课程
		lessonID := int64(rand.Intn(100) + 1)    // 1-100个课时
		score := float64(rand.Intn(50) + 50)     // 50-100分
		score = float64(int(score*100)) / 100    // 保留两位小数
		typeIndex := rand.Intn(len(scoreTypes))

		scoreRecords = append(scoreRecords, model.ScoreRecord{
		StudentID: studentID,
		CourseID:  courseID,
		LessonID:  lessonID,
		Score:     score,
		Type:      scoreTypes[typeIndex],
	})
	}

	// 批量插入数据
	if err := db.Create(&scoreRecords).Error; err != nil {
		fmt.Printf("Failed to insert test data: %v\n", err)
		os.Exit(1)
	}
}