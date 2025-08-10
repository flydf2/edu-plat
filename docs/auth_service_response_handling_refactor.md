# auth_service_response_handling_refactor

## 修改背景
在登录认证流程中，处理用户服务响应的逻辑直接内嵌在`Login`函数中，导致函数较为冗长且难以维护。为了提高代码的可维护性和可读性，我们将这部分逻辑抽取成独立的函数。

## 修改内容
1. 创建了新函数`handleUserServiceResponse`，专门用于处理用户服务的响应
2. 修改了`Login`函数，使其调用这个新函数

## 新函数详情
```go
// 处理用户服务响应
func (s *authService) handleUserServiceResponse(ctx context.Context, resp *http.Response, username string, ipAddress string, userAgent string) (int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if resp.StatusCode != http.StatusOK {
		// 记录失败的登录尝试
		if err := s.repo.RecordLoginLog(ctx, 0, username, ipAddress, userAgent, false, fmt.Sprintf("User service returned status code: %d", resp.StatusCode)); err != nil {
			log.Warn("Failed to record login log", zap.Error(err))
		}
		log.Error("User service returned non-200 status code", zap.Int("statusCode", resp.StatusCode))
		return 0, fmt.Errorf("invalid credentials: user service returned status code %d", resp.StatusCode)
	}

	// 解析响应
	var loginResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&loginResponse); err != nil {
		log.Error("Failed to decode user service response", zap.Error(err))
		return 0, err
	}

	// 提取用户ID
	userData, ok := loginResponse["data"].(map[string]interface{})["user"].(map[string]interface{})
	if !ok {
		log.Error("Invalid response structure from user service")
		return 0, errors.New("invalid response from user service")
	}

	userIDFloat, ok := userData["id"].(float64)
	if !ok {
		log.Error("Failed to get user ID from response")
		return 0, errors.New("invalid user ID in response")
	}

	return int64(userIDFloat), nil
}
```

## 函数功能
- 检查用户服务响应的状态码
- 记录失败的登录尝试
- 解析响应体获取用户数据
- 提取并返回用户ID

## 调用方式
在`Login`函数中，通过以下方式调用新函数：
```go
// 处理用户服务响应
userID, err := s.handleUserServiceResponse(ctx, resp, username, ipAddress, userAgent)
if err != nil {
	return "", "", err
}
```

## 修改收益
1. 提高了代码的可读性和可维护性
2. 减少了`Login`函数的复杂度
3. 实现了代码的单一职责原则
4. 便于后续对响应处理逻辑进行扩展和修改

## 修改时间
"+time.Now().Format("2006-01-02 15:04:05")+"