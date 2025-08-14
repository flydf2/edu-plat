package migrations

import (
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/model"
	"gorm.io/gorm"
)

// CreateMessageTables 消息服务表创建迁移
// 这个迁移文件使用internal/model中定义的结构体，避免重复定义
// 结构体包括：Message, Chat, ChatMember, User, MessageReadReceipt
type CreateMessageTables struct{}

// Up 创建消息服务相关表
func (m *CreateMessageTables) Up(db *gorm.DB) error {
	// 按依赖顺序创建表，先创建基础表，再创建关联表
	tables := []interface{}{
		&model.User{},
		&model.Chat{},
		&model.ChatMember{},
		&model.Message{},
		&model.MessageReadReceipt{},
	}
	
	for _, table := range tables {
		if err := db.Migrator().CreateTable(table); err != nil {
			return err
		}
	}
	
	return nil
}

// Down 删除消息服务相关表
func (m *CreateMessageTables) Down(db *gorm.DB) error {
	// 按依赖顺序删除表
	tables := []interface{}{
		&model.MessageReadReceipt{},
		&model.Message{},
		&model.ChatMember{},
		&model.Chat{},
		&model.User{},
	}
	
	for _, table := range tables {
		if err := db.Migrator().DropTable(table); err != nil {
			return err
		}
	}
	return nil
}