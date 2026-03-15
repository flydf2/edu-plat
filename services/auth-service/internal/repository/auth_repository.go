package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/database"
	"gorm.io/gorm"
)

// AuthRepository 认证仓库接口
type AuthRepository interface {
	// 创建令牌
	CreateToken(ctx context.Context, userID int64, tokenHash string, tokenType string, expiresAt time.Time) error
	// 根据用户ID查找访问令牌
	FindAccessTokenByUserID(ctx context.Context, userId string) (*AuthToken, error)
	// 查找令牌
	FindTokenByHash(ctx context.Context, tokenHash string) (*AuthToken, error)
	// 使令牌失效
	InvalidateToken(ctx context.Context, tokenHash string) error
	// 使用户的所有令牌失效
	InvalidateUserTokens(ctx context.Context, userID int64) error
	// 记录登录日志
	RecordLoginLog(ctx context.Context, userID int64, username string, ipAddress string, userAgent string, loginStatus bool, message string) error
	// 存储验证码
	StoreCaptcha(ctx context.Context, captchaId string, captchaCode string, expiresAt time.Time) error
	// 验证验证码
	VerifyCaptcha(ctx context.Context, captchaId string, captchaCode string) bool
	// 根据用户ID和令牌类型获取令牌列表
	GetUserTokensByType(ctx context.Context, userID int64, tokenType string) ([]*AuthToken, error)
}

// authRepository 认证仓库实现
type authRepository struct {
	db    *gorm.DB
	redis database.RedisClient
}

// NewAuthRepository 创建认证仓库实例
func NewAuthRepository(db *gorm.DB, redis database.RedisClient) AuthRepository {
	return &authRepository{
		db:    db,
		redis: redis,
	}
}
