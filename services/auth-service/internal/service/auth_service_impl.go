package service

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	mathrand "math/rand"
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/dchest/captcha"

	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/auth-service/remote/userservice"
	"github.com/golang-jwt/jwt/v5"
)

var UserServiceClient *userservice.UserServiceClient

// Login 登录认证
func (s *authService) Login(ctx context.Context, username string, password string, ipAddress string, userAgent string) (string, string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 调用用户服务验证用户凭据 (通过HTTP API)
	userID, userData, err := userservice.GetUserServiceClient().CreateUserServiceRequest(ctx, username, password, ipAddress, userAgent, s.repo)
	if err != nil {
		return "", "", err
	}
	userData = map[string]interface{}{
		"role":       userData["role"],
		"avatar_url": userData["avatar_url"],
		"phone":      userData["phone"],
		"email":      userData["email"],
		"status":     userData["status"],
	}
	// 生成访问令牌和刷新令牌
	accessToken, err := s.generateAccessToken(userID, username, userData)
	if err != nil {
		log.Error("Failed to generate access token", zap.Error(err))
		return "", "", err
	}

	refreshToken, err := s.generateRefreshToken(userID, username)
	if err != nil {
		log.Error("Failed to generate refresh token", zap.Error(err))
		return "", "", err
	}

	// 记录登录日志
	if err := s.repo.RecordLoginLog(ctx, userID, username, ipAddress, userAgent, true, "Login successful"); err != nil {
		log.Warn("Failed to record login log", zap.Error(err))
	}

	return accessToken, refreshToken, nil
}

// Logout 登出
func (s *authService) Logout(ctx context.Context, token string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 解析令牌获取用户信息
	claims, err := s.parseToken(token)
	if err != nil {
		log.Error("Failed to parse token", zap.Error(err))
		return err
	}

	// 2. 使令牌失效
	if err := s.repo.InvalidateToken(ctx, token); err != nil {
		log.Error("Failed to invalidate token", zap.Error(err))
		return err
	}

	log.Info("User logged out successfully", zap.String("userID", claims.UserID))
	return nil
}

// RefreshToken 刷新令牌
func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 查找刷新令牌
	token, err := s.repo.FindTokenByHash(ctx, refreshToken)
	if err != nil {
		log.Error("Failed to find refresh token", zap.Error(err))
		return "", "", err
	}

	// 2. 验证令牌类型
	if token.TokenType != "refresh" {
		log.Warn("Invalid token type for refresh", zap.String("tokenType", token.TokenType))
		return "", "", errors.New("invalid token type for refresh")
	}

	// 获取用户访问令牌的信息内容
	accessToken, err := s.repo.FindAccessTokenByUserID(ctx, strconv.FormatInt(token.UserID, 10))
	// 获取原始临牌的信息内容
	claims, err := s.parseToken(accessToken.TokenHash)
	if err != nil {
		log.Error("Failed to parse token", zap.Error(err))
		return "", "", err
	}
	// 3. 生成新的访问令牌和刷新令牌
	newAccessToken, err := s.generateAccessToken(token.UserID, claims.Username, claims.UserData)
	if err != nil {
		log.Error("Failed to generate new access token", zap.Error(err))
		return "", "", err
	}

	newRefreshToken, err := s.generateRefreshToken(token.UserID, "")
	if err != nil {
		log.Error("Failed to generate new refresh token", zap.Error(err))
		return "", "", err
	}

	// 4. 使旧的刷新令牌失效
	if err := s.repo.InvalidateToken(ctx, refreshToken); err != nil {
		log.Warn("Failed to invalidate old refresh token", zap.Error(err))
	}

	return newAccessToken, newRefreshToken, nil
}

// ValidateToken 验证令牌
func (s *authService) ValidateToken(ctx context.Context, token string) (int64, string, map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 查找令牌
	_, err := s.repo.FindTokenByHash(ctx, token)
	if err != nil {
		log.Error("Failed to find token", zap.Error(err))
		return 0, "", nil, err
	}

	// 2. 解析令牌
	claims, err := s.parseToken(token)
	if err != nil {
		log.Error("Failed to parse token", zap.Error(err))
		return 0, "", nil, err
	}

	// 3. 验证令牌是否过期
	if time.Now().After(claims.ExpiresAt.Time) {
		log.Warn("Token expired", zap.String("tokenHash", token))
		return 0, "", nil, errors.New("token expired")
	}

	// 转换UserID为int64类型
	userIDInt64, err := strconv.ParseInt(claims.UserID, 10, 64)
	if err != nil {
		log.Error("Failed to convert userID to int64", zap.Error(err))
		return 0, "", nil, err
	}

	return userIDInt64, claims.Username, claims.UserData, nil
}

// generateRandomNumberString 生成指定长度的随机数字字符串
func generateRandomNumberString(length int) string {
	const digits = "0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = digits[mathrand.Intn(len(digits))]
	}
	return string(result)
}

// GenerateCaptcha 生成验证码
func (s *authService) GenerateCaptcha(ctx context.Context) (string, string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 生成验证码ID
	captchaID := captcha.NewLen(4)

	// 生成只包含数字的验证码代码（4位）
	captchaCode := make([]byte, 4)
	for i := range captchaCode {
		// 生成0-9之间的随机整数作为验证码值
		captchaCode[i] = byte(mathrand.Intn(10))
	}

	// 转换为字符串形式存储到Redis
	captchaCodeStr := fmt.Sprintf("%d%d%d%d", captchaCode[0], captchaCode[1], captchaCode[2], captchaCode[3])

	// 存储验证码到Redis，设置5分钟过期
	expiryTime := time.Now().Add(10 * time.Minute)
	err := s.repo.StoreCaptcha(ctx, captchaID, captchaCodeStr, expiryTime)
	if err != nil {
		log.Error("Failed to store captcha", zap.Error(err))
		return "", "", err
	}

	// 生成验证码图片
	var buf bytes.Buffer
	img := captcha.NewImage(captchaID, captchaCode, 200, 80)
	if err := png.Encode(&buf, img); err != nil {
		log.Error("Failed to encode captcha image", zap.Error(err))
		return "", "", err
	}

	// 转换为base64
	imageBase64 := base64.StdEncoding.EncodeToString(buf.Bytes())

	log.Info("Captcha generated successfully")
	return captchaID, imageBase64, nil
}

// VerifyCaptcha 验证验证码
func (s *authService) VerifyCaptcha(ctx context.Context, captchaId string, captchaCode string) bool {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 调用仓库层验证验证码
	valid := s.repo.VerifyCaptcha(ctx, captchaId, captchaCode)
	if !valid {
		log.Info("Captcha verification failed")
	}

	return valid
}

// generateAccessToken 生成访问令牌
func (s *authService) generateAccessToken(userID int64, username string, userData map[string]interface{}) (string, error) {
	// 创建声明
	claims := &Claims{
		UserID:    fmt.Sprintf("%d", userID),
		Username:  username,
		UserData:  userData,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.accessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	// 创建令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名并获取完整的编码后的字符串令牌
	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	// 存储令牌到数据库
	if err := s.repo.CreateToken(context.Background(), userID, signedToken, "access", claims.ExpiresAt.Time); err != nil {
		return "", err
	}

	return signedToken, nil
}

// generateRefreshToken 生成刷新令牌
func (s *authService) generateRefreshToken(userID int64, username string) (string, error) {
	// 创建声明
	claims := &Claims{
		UserID:    fmt.Sprintf("%d", userID),
		Username:  "", // 刷新令牌不需要存储用户名
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.refreshTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	// 创建令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名并获取完整的编码后的字符串令牌
	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	// 存储刷新令牌到数据库
	if err := s.repo.CreateToken(context.Background(), userID, signedToken, "refresh", claims.ExpiresAt.Time); err != nil {
		return "", err
	}

	return signedToken, nil
}

// parseToken 解析令牌
func (s *authService) parseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// generateRandomString 生成指定长度的随机字符串
func generateRandomString(length int) string {
	bytes := make([]byte, length)
	crand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)[:length]
}

// Claims JWT声明
type Claims struct {
	UserID       string                 `json:"user_id"`
	Username     string                 `json:"username"`
	UserData     map[string]interface{} `json:"user_data"`
	TokenType    string                 `json:"token_type"`
	Description  string                 `json:"description,omitempty"`
	jwt.RegisteredClaims
}

// GeneratePermanentToken 生成永久令牌
func (s *authService) GeneratePermanentToken(ctx context.Context, accessToken string, description string) (string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 验证访问令牌
	userID, username, userData, err := s.ValidateToken(ctx, accessToken)
	if err != nil {
		log.Error("Failed to validate access token", zap.Error(err))
		return "", err
	}

	// 2. 生成永久令牌
	claims := &Claims{
		UserID:      fmt.Sprintf("%d", userID),
		Username:    username,
		UserData:    userData,
		TokenType:   "permanent",
		Description: description,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(100 * 365 * 24 * time.Hour)), // 100年过期
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	// 创建令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名并获取完整的编码后的字符串令牌
	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		log.Error("Failed to generate permanent token", zap.Error(err))
		return "", err
	}

	// 存储令牌到数据库
	if err := s.repo.CreateToken(context.Background(), userID, signedToken, "permanent", claims.ExpiresAt.Time); err != nil {
		log.Error("Failed to store permanent token", zap.Error(err))
		return "", err
	}

	log.Info("Permanent token generated successfully", zap.String("userID", claims.UserID))
	return signedToken, nil
}

// RevokePermanentToken 撤销永久令牌
func (s *authService) RevokePermanentToken(ctx context.Context, token string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 解析令牌获取用户信息
	claims, err := s.parseToken(token)
	if err != nil {
		log.Error("Failed to parse token", zap.Error(err))
		return err
	}

	// 2. 验证令牌类型
	if claims.TokenType != "permanent" {
		log.Warn("Invalid token type for revocation", zap.String("tokenType", claims.TokenType))
		return errors.New("invalid token type for revocation")
	}

	// 3. 使令牌失效
	if err := s.repo.InvalidateToken(ctx, token); err != nil {
		log.Error("Failed to revoke permanent token", zap.Error(err))
		return err
	}

	log.Info("Permanent token revoked successfully", zap.String("userID", claims.UserID))
	return nil
}

// GetUserPermanentTokens 获取用户的永久令牌列表
func (s *authService) GetUserPermanentTokens(ctx context.Context, userID int64) ([]*PermanentTokenInfo, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 从数据库获取用户的永久令牌
	tokens, err := s.repo.GetUserTokensByType(ctx, userID, "permanent")
	if err != nil {
		log.Error("Failed to get user permanent tokens", zap.Error(err))
		return nil, err
	}

	// 2. 转换为PermanentTokenInfo
	var tokenInfos []*PermanentTokenInfo
	for _, token := range tokens {
		tokenInfos = append(tokenInfos, &PermanentTokenInfo{
			Token:       token.TokenHash,
			Description: "", // 这里需要从token中解析描述信息
			CreatedAt:   token.CreatedAt,
		})
	}

	return tokenInfos, nil
}
