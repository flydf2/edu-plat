package userservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"go.uber.org/zap"

	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/logger"
	// 由于无法导入 github.com/pingcap/log，使用项目中已有的日志模块
	// 原代码中已经导入了 logger 包，故移除该无效导入
)

// 用户服务客户端结构体，封装对用户服务的调用
type UserServiceClient struct {
	userServiceURL string
}

// 创建用户服务客户端
func newUserServiceClient(userServiceURL string) *UserServiceClient {
	return &UserServiceClient{
		userServiceURL: userServiceURL,
	}
}

var UserServiceURL string

func InitServiceClient(userServiceURL string) error {
	UserServiceURL = userServiceURL
	return nil
}
func (c *UserServiceClient) GetUserServiceURL() string {
	return c.userServiceURL
}
func GetUserServiceClient() *UserServiceClient {
	return &UserServiceClient{
		userServiceURL: UserServiceURL,
	}
}

// 创建用户服务请求
func (c *UserServiceClient) CreateUserServiceRequest(ctx context.Context, username string, password string, ipAddress string, userAgent string, repo repository.AuthRepository) (int64, map[string]interface{}, error) {
	data := map[string]string{
		"username": username,
		"password": password,
	}
	api := "/api/v1/users/login"
	req, err := c.createRequest(ctx, api, data)
	if err != nil {
		return 0, nil, err
	}
	// 处理用户服务响应
	userID, userData, err := c.handleUserServiceResponse(ctx, req, username, ipAddress, userAgent, repo)
	if err != nil {
		return 0, nil, err
	}

	return userID, userData, nil
}
func (c *UserServiceClient) createRequest(ctx context.Context, api string, data map[string]string) (*http.Request, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal login data", zap.Error(err))
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.userServiceURL+api, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error("Failed to create request", zap.Error(err))
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// 处理用户服务响应
func (c *UserServiceClient) handleUserServiceResponse(ctx context.Context, req *http.Request, username string, ipAddress string, userAgent string, repo repository.AuthRepository) (int64, map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error("Failed to call user service", zap.Error(err))
		return 0, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// 记录失败的登录尝试
		if err := repo.RecordLoginLog(ctx, 0, username, ipAddress, userAgent, false, fmt.Sprintf("User service returned status code: %d", resp.StatusCode)); err != nil {
			log.Warn("Failed to record login log", zap.Error(err))
		}
		log.Error("User service returned non-200 status code", zap.Int("statusCode", resp.StatusCode))
		return 0, nil, fmt.Errorf("invalid credentials: user service returned status code %d", resp.StatusCode)
	}

	// 解析响应
	var loginResponse map[string]interface{}
	// 打印响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("Failed to read response body", zap.Error(err))
		return 0, nil, err
	}
	log.Info("User service response body", zap.String("body", string(body)))
	if err := json.Unmarshal(body, &loginResponse); err != nil {
		log.Error("Failed to decode user service response", zap.Error(err))
		return 0, nil, err
	}

	// 提取用户ID
	userData, ok := loginResponse["data"].(map[string]interface{})["user"].(map[string]interface{})
	if !ok {
		log.Error("Invalid response structure from user service")
		return 0, nil, errors.New("invalid response from user service")
	}

	userIDFloat, ok := userData["id"].(float64)
	if !ok {
		log.Error("Failed to get user ID from response")
		return 0, nil, errors.New("invalid user ID in response")
	}

	return int64(userIDFloat), userData, nil
}
