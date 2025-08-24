package migrations

import (
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"gorm.io/gorm"
)

// RunMigrationsScoreRecords 使用GORM运行score_records表的数据库迁移
func RunMigrationsScoreRecords(db *gorm.DB) error {
	// 自动迁移创建表
	if err := db.AutoMigrate(&model.ScoreRecord{}); err != nil {
		return fmt.Errorf("failed to auto-migrate score_records table: %v", err)
	}

	// 添加索引
	if err := addScoreRecordsIndexes(db); err != nil {
		return fmt.Errorf("failed to add indexes to score_records table: %v", err)
	}

	return nil
}

// addScoreRecordsIndexes 为score_records表添加索引
func addScoreRecordsIndexes(db *gorm.DB) error {
	// 为course_service_score_records表添加索引
	if err := db.Exec("ALTER TABLE course_service_score_records ADD INDEX idx_student_id (student_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("ALTER TABLE course_service_score_records ADD INDEX idx_course_id (course_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("ALTER TABLE course_service_score_records ADD INDEX idx_lesson_id (lesson_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("ALTER TABLE course_service_score_records ADD INDEX idx_type (type)").Error; err != nil {
		return err
	}

	// 添加复合索引
	if err := db.Exec("ALTER TABLE course_service_score_records ADD UNIQUE INDEX idx_student_course_lesson (student_id, course_id, lesson_id)").Error; err != nil {
		return err
	}

	return nil
}
