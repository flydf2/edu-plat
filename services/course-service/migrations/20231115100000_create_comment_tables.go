package migrations

import (
	"context"

	"gorm.io/gorm"
)

// CreateCommentTables 创建评论相关表
func CreateCommentTables(tx *gorm.DB) error {
	// 创建评论表
	if err := tx.WithContext(context.Background()).Exec(`
		CREATE TABLE IF NOT EXISTS course_service_comments (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			course_id BIGINT NOT NULL,
			user_id BIGINT NOT NULL,
			content TEXT NOT NULL,
			rating DECIMAL(3,2) NOT NULL CHECK (rating >= 0 AND rating <= 5),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP NULL,
			INDEX idx_course_id (course_id),
			INDEX idx_user_id (user_id),
			INDEX idx_deleted_at (deleted_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`).Error; err != nil {
		return err
	}

	// 创建评分汇总表
	if err := tx.WithContext(context.Background()).Exec(`
		CREATE TABLE IF NOT EXISTS course_service_rating_summaries (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			course_id BIGINT NOT NULL UNIQUE,
			average DECIMAL(3,2) NOT NULL,
			count INT NOT NULL,
			five_star INT NOT NULL DEFAULT 0,
			four_star INT NOT NULL DEFAULT 0,
			three_star INT NOT NULL DEFAULT 0,
			two_star INT NOT NULL DEFAULT 0,
			one_star INT NOT NULL DEFAULT 0,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			UNIQUE INDEX idx_course_id (course_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`).Error; err != nil {
		return err
	}

	return nil
}

// DropCommentTables 删除评论相关表
func DropCommentTables(tx *gorm.DB) error {
	if err := tx.WithContext(context.Background()).Exec("DROP TABLE IF EXISTS course_service_comments").Error; err != nil {
		return err
	}

	if err := tx.WithContext(context.Background()).Exec("DROP TABLE IF EXISTS course_service_rating_summaries").Error; err != nil {
		return err
	}

	return nil
}
