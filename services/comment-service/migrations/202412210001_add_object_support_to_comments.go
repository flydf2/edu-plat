package migrations

import (
	"gorm.io/gorm"
)

// AddObjectSupportUp 添加通用对象评论支持
func AddObjectSupportUp(db *gorm.DB) error {
	// 添加 object_type 和 object_id 字段到评论表
	if err := db.Exec(`
		ALTER TABLE comment_service_comments 
		ADD COLUMN object_type VARCHAR(50) NOT NULL DEFAULT 'course' AFTER id,
		ADD COLUMN object_id BIGINT NOT NULL DEFAULT 0 AFTER object_type,
		ADD INDEX idx_object_type_id (object_type, object_id)
	`).Error; err != nil {
		return err
	}

	// 添加 object_type 和 object_id 字段到评分汇总表
	if err := db.Exec(`
		ALTER TABLE comment_service_rating_summaries 
		ADD COLUMN object_type VARCHAR(50) NOT NULL DEFAULT 'course' AFTER id,
		ADD COLUMN object_id BIGINT NOT NULL DEFAULT 0 AFTER object_type,
		ADD UNIQUE INDEX idx_object_type_id (object_type, object_id)
	`).Error; err != nil {
		return err
	}

	// 更新现有数据的 object_type 和 object_id
	// 对于现有课程评论，设置 object_type='course', object_id=course_id
	if err := db.Exec(`
		UPDATE comment_service_comments 
		SET object_type = 'course', object_id = course_id 
		WHERE object_type = 'course' AND object_id = 0
	`).Error; err != nil {
		return err
	}

	// 更新现有评分汇总数据
	if err := db.Exec(`
		UPDATE comment_service_rating_summaries 
		SET object_type = 'course', object_id = course_id 
		WHERE object_type = 'course' AND object_id = 0
	`).Error; err != nil {
		return err
	}

	return nil
}

// AddObjectSupportDown 回滚通用对象评论支持
func AddObjectSupportDown(db *gorm.DB) error {
	// 删除 object_type 和 object_id 字段
	if err := db.Exec(`
		ALTER TABLE comment_service_comments 
		DROP INDEX idx_object_type_id,
		DROP COLUMN object_id,
		DROP COLUMN object_type
	`).Error; err != nil {
		return err
	}

	if err := db.Exec(`
		ALTER TABLE comment_service_rating_summaries 
		DROP INDEX idx_object_type_id,
		DROP COLUMN object_id,
		DROP COLUMN object_type
	`).Error; err != nil {
		return err
	}

	return nil
}
