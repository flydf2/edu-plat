package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/logger"
	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

// InitRedis 初始化Redis连接
func InitRedis(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	// 测试连接
	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	// logger.Info("Successfully connected to Redis")

	return client, nil
}

// Close 关闭Redis连接
func Close(client *redis.Client) {
	if client != nil {
		if err := client.Close(); err != nil {
			logger.Error("Failed to close Redis connection: %v", err)
		} else {
			// logger.Info("Redis connection closed")
		}
	}
}

// Set 设置键值对
func Set(client *redis.Client, key string, value interface{}, expiration time.Duration) error {
	return client.Set(ctx, key, value, expiration).Err()
}

// Get 获取键值对
func Get(client *redis.Client, key string) (string, error) {
	return client.Get(ctx, key).Result()
}

// Del 删除键值对
func Del(client *redis.Client, key string) error {
	return client.Del(ctx, key).Err()
}

// Exists 检查键是否存在
func Exists(client *redis.Client, key string) (bool, error) {
	count, err := client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
