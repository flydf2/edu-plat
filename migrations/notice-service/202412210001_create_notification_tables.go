package migrations

import (
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/model"
	"gorm.io/gorm"
)

// CreateNotificationTables 创建通知表迁移
 type CreateNotificationTables struct {}

// Up 执行迁移
func (m *CreateNotificationTables) Up(db *gorm.DB) error {
	// 创建通知表
	return db.AutoMigrate(&model.Notification{})
}

// Down 回滚迁移
func (m *CreateNotificationTables) Down(db *gorm.DB) error {
	// 删除通知表
	return db.Migrator().DropTable("notice_service_notifications")
}