package repository

import (
	"context"
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// CreateToken 创建令牌
func (r *authRepository) CreateToken(ctx context.Context, userID int64, tokenHash string, tokenType string, expiresAt time.Time) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	token := &AuthToken{
		UserID:    userID,
		TokenHash: tokenHash,
		TokenType: tokenType,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}

	if err := r.db.WithContext(ctx).Create(token).Error; err != nil {
		log.Error("Failed to create token", zap.Error(err))
		return err
	}

	// 将令牌存入Redis，设置过期时间
	expiration := time.Until(expiresAt)
	if err := r.redis.Set(ctx, "token:"+tokenHash, userID, expiration); err != nil {
		log.Warn("Failed to cache token in Redis", zap.Error(err))
		// 这里不返回错误，因为数据库操作已经成功
	}

	return nil
}

func (r *authRepository) FindAccessTokenByUserID(ctx context.Context, userId string) (*AuthToken, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)
	// 从数据库查找详细信息
	token := &AuthToken{}

	result := r.db.WithContext(ctx).Where("user_id = ? AND expires_at > ?", userId, time.Now()).Order("id desc").First(token)
	if result.Error != nil {
		log.Error("Failed to find token in database", zap.Error(result.Error))
		return nil, result.Error
	}
	return token, nil
}

// FindTokenByHash 查找令牌
func (r *authRepository) FindTokenByHash(ctx context.Context, tokenHash string) (*AuthToken, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 先从Redis查找
	userID, err := r.redis.Get(ctx, "token:"+tokenHash)
	if err == nil && userID != "" {
		// 从数据库查找详细信息
		token := &AuthToken{}
		result := r.db.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).First(token)
		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// 数据库中不存在或已过期，从Redis删除
				r.redis.Del(ctx, "token:"+tokenHash)
				log.Warn("Token not found in database or expired", zap.String("tokenHash", tokenHash))
				return nil, errors.New("invalid or expired token")
			}
			log.Error("Failed to find token in database", zap.Error(result.Error))
			return nil, result.Error
		}
		return token, nil
	}
	// Redis中不存在，从数据库查找
	token := &AuthToken{}
	result := r.db.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).First(token)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("Token not found in database or expired", zap.String("tokenHash", tokenHash))
			return nil, errors.New("invalid or expired token")
		}
		log.Error("Failed to find token in database", zap.Error(result.Error))
		return nil, result.Error
	}

	// 将令牌存入Redis，设置过期时间
	expiration := time.Until(token.ExpiresAt)
	if err := r.redis.Set(ctx, "token:"+tokenHash, token.UserID, expiration); err != nil {
		log.Warn("Failed to cache token in Redis", zap.Error(err))
	}

	return token, nil
}

// InvalidateToken 使令牌失效
func (r *authRepository) InvalidateToken(ctx context.Context, tokenHash string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 从数据库删除令牌
	result := r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&AuthToken{})
	if result.Error != nil {
		log.Error("Failed to delete token from database", zap.Error(result.Error))
		return result.Error
	}

	// 从Redis删除令牌
	if err := r.redis.Del(ctx, "token:"+tokenHash); err != nil {
		log.Warn("Failed to delete token from Redis", zap.Error(err))
	}

	return nil
}

// StoreCaptcha 存储验证码
func (r *authRepository) StoreCaptcha(ctx context.Context, captchaId string, captchaCode string, expiresAt time.Time) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)
	// 存储验证码到Redis，设置过期时间
	// 创建一个新的context，减少超时时间以快速失败
	// redisCtx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	// defer cancel()

	// fmt.Println("Starting Redis operations...")

	// // 先测试Redis连接
	// pingStart := time.Now()
	// if err := r.redis.Ping(redisCtx); err != nil {
	// 	fmt.Printf("ping error after %v: %v\n", time.Since(pingStart), err)
	// 	log.Error("Failed to ping Redis", zap.Error(err))
	// 	return err
	// }
	// fmt.Printf("Redis ping successful in %v\n", time.Since(pingStart))

	// 存储验证码
	key := "captcha:" + captchaId

	// 计算过期时间（从现在到expiresAt的持续时间）
	expiration := time.Until(expiresAt)
	if expiration < 0 {
		expiration = 0
	}

	if err := r.redis.Set(ctx, key, captchaCode, expiration); err != nil {
		log.Error("Failed to store captcha in Redis", zap.Error(err))
		return err
	}
	// fmt.Printf("Redis set successful in %v\n", time.Since(setStart))
	// fmt.Println("Successfully stored captcha in Redis")
	return nil
}

// VerifyCaptcha 验证验证码
func (r *authRepository) VerifyCaptcha(ctx context.Context, captchaId string, captchaCode string) bool {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 从Redis获取验证码
	storedCode, err := r.redis.Get(ctx, "captcha:"+captchaId)
	if err != nil {
		log.Warn("Failed to get captcha from Redis", zap.Error(err))
		return false
	}

	// 验证验证码
	if storedCode != captchaCode {
		log.Warn("Invalid captcha code", zap.String("captchaId", captchaId))
		return false
	}

	// 验证码验证成功后删除
	if err := r.redis.Del(ctx, "captcha:"+captchaId); err != nil {
		log.Warn("Failed to delete captcha from Redis", zap.Error(err))
	}

	return true
}

// InvalidateUserTokens 使用户的所有令牌失效
func (r *authRepository) InvalidateUserTokens(ctx context.Context, userID int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 获取用户所有有效令牌
	var tokens []AuthToken
	result := r.db.WithContext(ctx).Where("user_id = ? AND expires_at > ?", userID, time.Now()).Find(&tokens)
	if result.Error != nil {
		log.Error("Failed to find user tokens", zap.Error(result.Error))
		return result.Error
	}

	// 从数据库删除用户所有令牌
	result = r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&AuthToken{})
	if result.Error != nil {
		log.Error("Failed to delete user tokens from database", zap.Error(result.Error))
		return result.Error
	}

	// 从Redis删除用户所有令牌
	for _, token := range tokens {
		if err := r.redis.Del(ctx, "token:"+token.TokenHash); err != nil {
			log.Warn("Failed to delete user token from Redis", zap.Error(err), zap.String("tokenHash", token.TokenHash))
		}
	}

	return nil
}

// RecordLoginLog 记录登录日志
func (r *authRepository) RecordLoginLog(ctx context.Context, userID int64, username string, ipAddress string, userAgent string, loginStatus bool, message string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	loginLog := &LoginLog{
		UserID:      userID,
		Username:    username,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		LoginStatus: loginStatus,
		Message:     message,
		LoginTime:   time.Now(),
	}

	if err := r.db.WithContext(ctx).Create(loginLog).Error; err != nil {
		log.Error("Failed to record login log", zap.Error(err))
		return err
	}

	return nil
}

// GetUserTokensByType 根据用户ID和令牌类型获取令牌列表
func (r *authRepository) GetUserTokensByType(ctx context.Context, userID int64, tokenType string) ([]*AuthToken, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var tokens []*AuthToken
	result := r.db.WithContext(ctx).Where("user_id = ? AND token_type = ? AND expires_at > ?", userID, tokenType, time.Now()).Find(&tokens)
	if result.Error != nil {
		log.Error("Failed to get user tokens by type", zap.Error(result.Error), zap.Int64("userID", userID), zap.String("tokenType", tokenType))
		return nil, result.Error
	}

	return tokens, nil
}
