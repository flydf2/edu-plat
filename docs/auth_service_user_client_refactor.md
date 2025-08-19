# 认证服务用户服务客户端重构记录

## 重构背景
为了更好地封装对用户服务的调用，提高代码的可维护性和可扩展性，我们将`createUserServiceRequest`、`doUserServiceRequest`和`handleUserServiceResponse`三个方法重构到了一个新的`userServiceClient`结构体中。

## 重构内容
1. 创建了`userServiceClient`结构体，用于封装对用户服务的调用逻辑
2. 将三个方法重构为`userServiceClient`的方法
3. 更新`authService`结构体，使用`userServiceClient`指针替代原来的`userServiceURL`字符串
4. 提供`newUserServiceClient`工厂函数用于创建客户端实例
5. 更新`NewAuthService`函数，注入`userServiceClient`实例

## 新结构体和方法详情

### userServiceClient 结构体
```go
// 用户服务客户端结构体，封装对用户服务的调用
type userServiceClient struct {
	userServiceURL string
}
```

### 创建用户服务客户端
```go
// 创建用户服务客户端
func newUserServiceClient(userServiceURL string) *userServiceClient {
	return &userServiceClient{
		userServiceURL: userServiceURL,
	}
}
```

### 创建用户服务请求
```go
// 创建用户服务请求
func (c *userServiceClient) createUserServiceRequest(ctx context.Context, username string, password string) (*http.Request, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	data := map[string]string{
		"username": username,
		"password": password,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal login data", zap.Error(err))
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.userServiceURL+"/", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error("Failed to create request", zap.Error(err))
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}
```

### 执行用户服务请求
```go
func (c *userServiceClient) doUserServiceRequest(req *http.Request) (*http.Response, error) {
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error("Failed to call user service", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()
	return resp, nil
}
```

### 处理用户服务响应
```go
// 处理用户服务响应
func (c *userServiceClient) handleUserServiceResponse(ctx context.Context, resp *http.Response, username string, ipAddress string, userAgent string, repo repository.AuthRepository) (int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if resp.StatusCode != http.StatusOK {
		// 记录失败的登录尝试
		if err := repo.RecordLoginLog(ctx, 0, username, ipAddress, userAgent, false, fmt.Sprintf("User service returned status code: %d", resp.StatusCode)); err != nil {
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

### 更新后的 authService 结构体
```go
// 定义authService结构体
type authService struct {
	jwtSecret        []byte
	repo             repository.AuthRepository
	userServiceClient *userServiceClient
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
}
```

### 更新后的 NewAuthService 函数
```go
// NewAuthService 创建一个新的认证服务实例
func NewAuthService(repo repository.AuthRepository, jwtSecret string, userServiceURL string) service.AuthService {
	return &authService{
		repo:              repo,
		jwtSecret:         []byte(jwtSecret),
		userServiceClient: newUserServiceClient(userServiceURL),
		accessTokenExpiry:  24 * time.Hour,
		refreshTokenExpiry: 7 * 24 * time.Hour,
	}
}
```

## 调用方式变化
重构前在 Login 方法中的调用：
```go
req, err := s.createUserServiceRequest(ctx, username, password)
resp, err := s.doUserServiceRequest(req)
userID, err := s.handleUserServiceResponse(ctx, resp, username, ipAddress, userAgent)
```

重构后在 Login 方法中的调用：
```go
req, err := s.userServiceClient.createUserServiceRequest(ctx, username, password)
resp, err := s.userServiceClient.doUserServiceRequest(req)
userID, err := s.userServiceClient.handleUserServiceResponse(ctx, resp, username, ipAddress, userAgent, s.repo)
```

## 重构收益
1. **封装性更好**：将与用户服务交互的逻辑集中到一个结构体中
2. **关注点分离**：authService 不再直接处理 HTTP 请求细节
3. **可扩展性更强**：未来添加新的用户服务接口调用会更加方便
4. **可测试性提高**：可以更轻松地为用户服务交互编写单元测试
5. **代码更清晰**：明确了各组件的职责边界

## 后续工作
1. 为 userServiceClient 添加单元测试
2. 考虑添加更多的用户服务接口调用方法
3. 可能的话，添加请求重试和超时机制