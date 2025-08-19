package database

import (
	"context"
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/config"
	"github.com/go-redis/redis/v8"
)

func NewRedisClient(conf config.RedisConfig) (*redis.Client, error) {
	// 构建Redis地址
	addr := fmt.Sprintf("%s:%d", conf.Host, conf.Port)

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
