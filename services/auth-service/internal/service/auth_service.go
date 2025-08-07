package service

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/repository"
)

// AuthService 认证服务接口
type AuthService interface {
	// 登录认证
	Login(ctx context.Context, username string, password string, captchaId string, captchaCode string, ipAddress string, userAgent string) (string, string, error)
	// 登出
	Logout(ctx context.Context, token string) error
	// 刷新令牌
	RefreshToken(ctx context.Context, refreshToken string) (string, string, error)
	// 验证令牌
	ValidateToken(ctx context.Context, token string) (int64, string, error)
	// 生成验证码
	GenerateCaptcha(ctx context.Context) (string, string, error)
	// 验证验证码
	VerifyCaptcha(ctx context.Context, captchaId string, captchaCode string) bool
}

// authService 认证服务实现
type authService struct {
	repo repository.AuthRepository
	jwtSecret string
	accessTokenExpiry time.Duration
	refreshTokenExpiry time.Duration
	userServiceURL string
}

// NewAuthService 创建认证服务实例
func NewAuthService(repo repository.AuthRepository, jwtSecret string, accessTokenExpiry time.Duration, refreshTokenExpiry time.Duration, userServiceURL string) AuthService {
	return &authService{
		repo: repo,
		jwtSecret: jwtSecret,
		accessTokenExpiry: accessTokenExpiry,
		refreshTokenExpiry: refreshTokenExpiry,
		userServiceURL: userServiceURL,
	}
}