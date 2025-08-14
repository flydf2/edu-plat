package test

import (
	"fmt"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/model"
)

func TestForeignKeyConstraint(t *testing.T) {
	// 使用硬编码配置连接数据库
	dsn := "root:root@tcp(localhost:3306)/message_service?charset=utf8mb4&parseTime=True&loc=Local"
	
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("数据库连接失败: %v", err)
	}
	
	// 检查用户数量
	var userCount int64
	db.Model(&model.User{}).Count(&userCount)
	fmt.Printf("当前用户数量: %d\n", userCount)
	
	if userCount == 0 {
		t.Error("用户表为空，需要插入测试数据")
		return
	}
	
	// 显示所有用户
	var users []model.User
	db.Find(&users)
	fmt.Println("当前用户:")
	for _, user := range users {
		fmt.Printf("ID: %d, Username: %s, Nickname: %s\n", user.ID, user.Username, user.Nickname)
	}
	
	// 测试创建聊天室
	fmt.Println("\n测试创建聊天室...")
	chat := model.Chat{
		Name:      "测试聊天室",
		Type:      "private",
		CreatorID: 1, // 使用第一个测试用户
		Avatar:    "https://picsum.photos/200/200?random=chat1",
	}
	
	result := db.Create(&chat)
	if result.Error != nil {
		t.Errorf("创建聊天室失败: %v", result.Error)
	} else {
		fmt.Printf("创建聊天室成功，ID: %d\n", chat.ID)
	}
	
	// 测试创建消息
	fmt.Println("\n测试创建消息...")
	message := model.Message{
		ChatID:   chat.ID,
		SenderID: 1,
		Content:  "这是一条测试消息",
		Type:     "text",
	}
	
	result = db.Create(&message)
	if result.Error != nil {
		t.Errorf("创建消息失败: %v", result.Error)
	} else {
		fmt.Printf("创建消息成功，ID: %d\n", message.ID)
	}
	
	fmt.Println("\n外键约束验证完成！")
}