package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 测试gorm导入
	_, err := gorm.Open(mysql.Open("root:12345678@tcp(localhost:3306)/message_service?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		return
	}

	fmt.Println("Successfully imported gorm and connected to database")
}
