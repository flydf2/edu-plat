# auth_service_request_creation_refactor.md

## 修改背景
为了进一步优化代码结构，将用户服务请求构建逻辑从`Login`函数中分离出来，提高代码的可读性和可维护性，创建了单独的`createUserServiceRequest`函数。

## 修改内容
1. 创建了`createUserServiceRequest`函数，专门用于构建用户服务的HTTP请求
2. 修改了`Login`函数，调用新创建的`createUserServiceRequest`函数替代原有的请求构建代码

## 新函数详情
```go
// 创建用户服务请求
func (s *authService) createUserServiceRequest(ctx context.Context, username string, password string) (*http.Request, error) {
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

	req, err := http.NewRequestWithContext(ctx, "POST", s.userServiceURL + "/", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error("Failed to create request", zap.Error(err))
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}
```

### 函数参数
- `ctx`: 请求上下文
- `username`: 用户名
- `password`: 密码

### 返回值
- `*http.Request`: 构建好的HTTP请求对象
- `error`: 可能的错误

## 调用方式修改
原代码：
```go
// 调用用户服务验证用户凭据 (通过HTTP API)
client := &http.Client{}

data := map[string]string{
	"username": username,
	"password": password,
}
jsonData, err := json.Marshal(data)
if err != nil {
	log.Error("Failed to marshal login data", zap.Error(err))
	return "", "", err
}

req, err := http.NewRequestWithContext(ctx, "POST", s.userServiceURL +"/", bytes.NewBuffer(jsonData))
if err != nil {
	log.Error("Failed to create request", zap.Error(err))
	return "", "", err
}
req.Header.Set("Content-Type", "application/json")
```

新代码：
```go
// 调用用户服务验证用户凭据 (通过HTTP API)
client := &http.Client{}

req, err := s.createUserServiceRequest(ctx, username, password)
if err != nil {
	return "", "", err
}
```

## 修改收益
1. **关注点分离**：请求构建和请求处理逻辑分开，代码结构更清晰
2. **代码复用**：如果将来需要在其他地方调用用户服务，可以复用此函数
3. **可维护性提升**：修改请求构建逻辑只需在一处进行
4. **可读性提升**：`Login`函数代码量减少，主要逻辑更加突出
5. **单一职责原则**：每个函数只负责一项具体功能

## 总结
通过创建`createUserServiceRequest`函数，我们成功地将用户服务请求构建逻辑从`Login`函数中分离出来。这一修改符合良好的代码设计原则，提高了代码的可维护性和可读性，同时也为未来可能的代码复用奠定了基础。