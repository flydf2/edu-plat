package utils

import (
	"math/rand"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetUserIDFromContext(c *gin.Context) (int64, bool) {
	// 从上下文获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	userIDstr := userID.(string)
	userIDInt, err := strconv.ParseInt(userIDstr, 10, 64)
	if err != nil {
		return 0, false
	}
	return userIDInt, true
}

func GenerateTransactionID() string {
	return strconv.FormatInt(GetRandomInt64(), 10)
}

func GetRandomInt64() int64 {
	return int64(rand.Intn(1000000000000000000))
}
