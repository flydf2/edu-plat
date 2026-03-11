package database

import (
	"context"
	"fmt"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/config"
	"github.com/go-redis/redis/v8"
)

func NewRedisClient(conf config.RedisConfig) (*redis.Client, error) {
	// 构建Redis地址 - 将 %d 改为 %s 以匹配字符串类型的端口
	var port string
	port = strconv.Itoa(conf.Port)
	addr := fmt.Sprintf("%s:%s", conf.Host, port)

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: conf.Password,
		DB:       conf.DB,
	})

	// 测试连接
	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		return nil, err
	}

	return client, nil
}
