package migrations

import (
	"strings"
	
	"gorm.io/gorm"
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/model"
)

// RunMessageMigrations 运行消息相关表的迁移
func RunMessageMigrations(db *gorm.DB) error {
	// 使用 GORM 的 AutoMigrate 自动处理表创建和索引
	// AutoMigrate 会自动创建不存在的表，更新已存在的表结构
	err := db.AutoMigrate(
		&model.User{},
		&model.Chat{},
		&model.ChatMember{},
		&model.Message{},
		&model.MessageReadReceipt{},
	)
	if err != nil {
		// 如果是因为外键约束导致的问题，尝试禁用外键检查
		if isForeignKeyError(err) {
			db.Exec("SET FOREIGN_KEY_CHECKS = 0")
			defer db.Exec("SET FOREIGN_KEY_CHECKS = 1")
			
			// 重新尝试迁移
			err = db.AutoMigrate(
				&model.User{},
				&model.Chat{},
				&model.ChatMember{},
				&model.Message{},
				&model.MessageReadReceipt{},
			)
		}
		
		if err != nil {
			return err
		}
	}
	
	return nil
}

// isForeignKeyError 检查是否为外键相关错误
func isForeignKeyError(err error) bool {
	if err == nil {
		return false
	}
	
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "foreign key") ||
		strings.Contains(errStr, "referenced table") ||
		strings.Contains(errStr, "duplicate key")
}



// 使用internal/model中的结构体，避免重复定义
// 这里使用别名引用已有的模型