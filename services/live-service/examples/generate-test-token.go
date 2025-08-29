//go:build example

package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	// JWT密钥（与配置文件中的密钥一致）
	secretKey := "your-secret-key"

	// 创建token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":   1,
		"username":  "testuser",
		"user_type": "test",
		"exp":       time.Now().Add(time.Hour * 24).Unix(), // 24小时过期
	})

	// 签名token
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		fmt.Printf("生成token失败: %v\n", err)
		return
	}

	fmt.Printf("生成的测试token:\n%s\n", tokenString)
	fmt.Printf("\n使用方法:\n")
	fmt.Printf("在curl命令中添加header:\n")
	fmt.Printf("  -H \"Authorization: Bearer %s\"\n", tokenString)
}
