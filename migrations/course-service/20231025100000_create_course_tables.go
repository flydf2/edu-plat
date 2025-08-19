package migrations

import (
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"gorm.io/gorm"
)

// RunMigrations 使用GORM运行数据库迁移
func RunMigrations(db *gorm.DB) error {
	// 自动迁移创建表
	if err := db.AutoMigrate(
		&model.Course{},
		&model.Chapter{},
		&model.Lesson{},
		&model.Enrollment{},
	); err != nil {
		return fmt.Errorf("failed to auto-migrate: %v", err)
	}

	// 添加索引
	if err := addIndexes(db); err != nil {
		return fmt.Errorf("failed to add indexes: %v", err)
	}

	return nil
}

// addIndexes 为表添加索引
func addIndexes(db *gorm.DB) error {
	// 为courses表添加索引
	if err := db.Exec("ALTER TABLE course_service_courses ADD INDEX idx_teacher_id (teacher_id)").Error; err != nil {
		// return err
	}
	if err := db.Exec("ALTER TABLE course_service_courses ADD INDEX idx_category_id (category_id)").Error; err != nil {
	}
	if err := db.Exec("ALTER TABLE course_service_courses ADD INDEX idx_status (status)").Error; err != nil {
	}

	// 为chapters表添加索引
	if err := db.Exec("ALTER TABLE course_service_chapters ADD INDEX idx_course_id (course_id)").Error; err != nil {
	}
	if err := db.Exec("ALTER TABLE course_service_chapters ADD INDEX idx_sort_order (sort_order)").Error; err != nil {
	}

	// 为lessons表添加索引
	if err := db.Exec("ALTER TABLE course_service_lessons ADD INDEX idx_chapter_id (chapter_id)").Error; err != nil {
	}
	if err := db.Exec("ALTER TABLE course_service_lessons ADD INDEX idx_sort_order (sort_order)").Error; err != nil {
	}

	// 为enrollments表添加索引
	if err := db.Exec("ALTER TABLE course_service_enrollments ADD UNIQUE INDEX idx_user_course (user_id, course_id)").Error; err != nil {
	}
	if err := db.Exec("ALTER TABLE course_service_enrollments ADD INDEX idx_course_id (course_id)").Error; err != nil {
	}
	if err := db.Exec("ALTER TABLE course_service_enrollments ADD INDEX idx_order_id (order_id)").Error; err != nil {
	}
	if err := db.Exec("ALTER TABLE course_service_enrollments ADD INDEX idx_status (status)").Error; err != nil {
	}

	return nil
}
