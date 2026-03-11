package migrations

import (
	"gorm.io/gorm"
)

// AddTargetUserIDToNotifications 添加接收人ID字段到通知表迁移
type AddTargetUserIDToNotifications struct{}

// Up 执行迁移
func (m *AddTargetUserIDToNotifications) Up(db *gorm.DB) error {
	// 添加TargetUserID字段到通知表
	return db.Exec(`
		ALTER TABLE notice_service_notifications 
		ADD COLUMN target_user_id BIGINT UNSIGNED DEFAULT 0,
		ADD INDEX idx_target_user_id (target_user_id)
	`).Error
}

// Down 回滚迁移
func (m *AddTargetUserIDToNotifications) Down(db *gorm.DB) error {
	// 删除TargetUserID字段
	return db.Exec(`
		ALTER TABLE notice_service_notifications 
		DROP INDEX idx_target_user_id,
		DROP COLUMN target_user_id
	`).Error
}
