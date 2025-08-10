package grpc

import (
	"context"
	"log"
	"time"

	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/service"
	"github.com/golang/protobuf/ptypes/empty"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AuthServiceServerImpl 实现AuthServiceServer接口
type AuthServiceServerImpl struct {
	UnimplementedAuthServiceServer
	authService service.AuthService
}

// NewServer 创建新的gRPC服务器实现
func NewServer(authService service.AuthService) *AuthServiceServerImpl {
	return &AuthServiceServerImpl{
		authService: authService,
	}
}

// Login 实现登录方法
func (s *AuthServiceServerImpl) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	log.Printf("Received Login request: %v", req)

	// 获取IP和用户代理
	// 注意：在实际生产环境中，应该从上下文获取真实的IP和用户代理
	ipAddress := "127.0.0.1"
	userAgent := "grpc-client"

	// 调用服务层登录方法
	accessToken, refreshToken, err := s.authService.Login(
		ctx,
		req.Username,
		req.Password,
		ipAddress,
		userAgent,
	)

	if err != nil {
		return &LoginResponse{
				Code:    400,
				Message: err.Error(),
			},
			err
	}

	// 计算过期时间
	expiresAt := timestamppb.New(time.Now().Add(24 * time.Hour))

	return &LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresAt:    expiresAt,
			Code:         200,
			Message:      "Login successful",
		},
		nil
}

// RefreshToken 实现刷新令牌方法
func (s *AuthServiceServerImpl) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*RefreshTokenResponse, error) {
	log.Printf("Received RefreshToken request: %v", req)

	// 调用服务层刷新令牌方法
	newAccessToken, newRefreshToken, err := s.authService.RefreshToken(ctx, req.RefreshToken)

	if err != nil {
		return &RefreshTokenResponse{
				Code:    400,
				Message: err.Error(),
			},
			err
	}

	// 计算过期时间
	expiresAt := timestamppb.New(time.Now().Add(24 * time.Hour))

	return &RefreshTokenResponse{
			AccessToken:  newAccessToken,
			RefreshToken: newRefreshToken,
			ExpiresAt:    expiresAt,
			Code:         200,
			Message:      "Token refreshed successfully",
		},
		nil
}

// Logout 实现登出方法
func (s *AuthServiceServerImpl) Logout(ctx context.Context, req *LogoutRequest) (*empty.Empty, error) {
	log.Printf("Received Logout request: %v", req)

	// 调用服务层登出方法
	err := s.authService.Logout(ctx, req.RefreshToken)

	if err != nil {
		return nil, err
	}

	return &empty.Empty{}, nil
}

// ValidateToken 实现验证令牌方法
func (s *AuthServiceServerImpl) ValidateToken(ctx context.Context, req *ValidateTokenRequest) (*ValidateTokenResponse, error) {
	log.Printf("Received ValidateToken request: %v", req)

	// 调用服务层验证令牌方法
	userID, username, err := s.authService.ValidateToken(ctx, req.Token)

	if err != nil {
		return &ValidateTokenResponse{
				Valid:   false,
				Code:    400,
				Message: err.Error(),
			},
			err
	}

	return &ValidateTokenResponse{
			Valid:    true,
			UserId:   userID,
			Username: username,
			// 注意：这里简化处理，实际应用中应该从用户信息中获取角色
			Role:    "user",
			Code:    200,
			Message: "Token is valid",
		},
		nil
}

// GenerateCaptcha 实现生成验证码方法
func (s *AuthServiceServerImpl) GenerateCaptcha(ctx context.Context, req *GenerateCaptchaRequest) (*GenerateCaptchaResponse, error) {
	log.Printf("Received GenerateCaptcha request: %v", req)

	// 调用服务层生成验证码方法
	captchaID, imageBase64, err := s.authService.GenerateCaptcha(ctx)

	if err != nil {
		return &GenerateCaptchaResponse{
				Code:    400,
				Message: err.Error(),
			},
			err
	}

	return &GenerateCaptchaResponse{
			CaptchaId:    captchaID,
			CaptchaImage: imageBase64,
			Code:         200,
			Message:      "Captcha generated successfully",
		},
		nil
}

// VerifyCaptcha 实现验证验证码方法
func (s *AuthServiceServerImpl) VerifyCaptcha(ctx context.Context, req *VerifyCaptchaRequest) (*VerifyCaptchaResponse, error) {
	log.Printf("Received VerifyCaptcha request: %v", req)

	// 调用服务层验证验证码方法
	valid := s.authService.VerifyCaptcha(ctx, req.CaptchaId, req.CaptchaCode)

	if !valid {
		return &VerifyCaptchaResponse{
				Success: false,
				Code:    400,
				Message: "Invalid captcha",
			},
			nil
	}

	return &VerifyCaptchaResponse{
			Success: true,
			Code:    200,
			Message: "Captcha verified successfully",
		},
		nil
}
