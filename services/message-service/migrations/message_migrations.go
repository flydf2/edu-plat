package migrations

import (
	"gorm.io/gorm"

	"github.com/edt-platform/service-edt-plat/services/message-service/internal/model"
)

// RunMessageMigrations 运行消息相关表的迁移
func RunMessageMigrations(db *gorm.DB) error {
	// 自动迁移消息相关表
	if err := db.AutoMigrate(
		&model.Message{},
		&model.Chat{},
		&model.ChatMember{},
		&model.User{},
		&model.MessageReadReceipt{},
	); err != nil {
		return err
	}

	// 创建索引
	return createIndexes(db)
}

// createIndexes 创建数据库索引
func createIndexes(db *gorm.DB) error {
	// 为消息表创建索引
	err := db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_chat_id ON messages(chat_id)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_sender_id ON messages(sender_id)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_chat_created ON messages(chat_id, created_at)").Error
	if err != nil {
		return err
	}

	// 为聊天室表创建索引
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_chats_type ON chats(type)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_chats_created_by ON chats(created_by)").Error
	if err != nil {
		return err
	}

	// 为聊天成员表创建索引
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_chat_members_chat_id ON chat_members(chat_id)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_chat_members_user_id ON chat_members(user_id)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_chat_members_chat_user ON chat_members(chat_id, user_id)").Error
	if err != nil {
		return err
	}

	// 为已读回执表创建索引
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_message_read_receipts_message_id ON message_read_receipts(message_id)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_message_read_receipts_user_id ON message_read_receipts(user_id)").Error
	if err != nil {
		return err
	}
	
	err = db.Exec("CREATE INDEX IF NOT EXISTS idx_message_read_receipts_message_user ON message_read_receipts(message_id, user_id)").Error
	if err != nil {
		return err
	}
	
	return nil
}

// 使用internal/model中的结构体，避免重复定义
// 这里使用别名引用已有的模型