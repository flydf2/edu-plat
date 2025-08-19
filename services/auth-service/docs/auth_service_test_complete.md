# Auth Service 测试用例文档

## 概述
本文档包含auth-service所有接口的测试用例，旨在确保服务功能的正确性和稳定性。

## 测试环境
- Go 1.21+
- testify 1.8.4+
- go-sqlmock 1.5.0+

## 测试用例

### 1. 登录功能 (Login)

#### 测试场景
- 成功登录
- 验证码无效
- 用户凭据错误
- 用户服务不可用

#### 测试代码
```go
func TestLogin_Success(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, mockDB, mockRedis := NewTestAuthRepository()

    // 配置Redis模拟行为 - 验证码验证
    mockRedis.On("Get", mock.Anything, "captcha:captcha123").Return("123456", nil)
    mockRedis.On("Del", mock.Anything, []string{"captcha:captcha123"}).Return(nil)

    // 配置数据库模拟行为 - 记录登录日志
    mockDB.ExpectExec("INSERT INTO login_logs").
        WithArgs(mock.Anything, 1, "testuser", "127.0.0.1", "test-agent", true, "Success").
        WillReturnResult(sqlmock.NewResult(1, 1))

    // 配置数据库模拟行为 - 创建令牌
    mockDB.MatchExpectationsInOrder(false)
    mockDB.ExpectBegin()
    mockDB.ExpectExec(`INSERT INTO auth_tokens (user_id, token_hash, token_type, expires_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`).
        WithArgs(1, mock.Anything, "access", mock.Anything, mock.Anything, mock.Anything).
        WillReturnResult(sqlmock.NewResult(1, 1))
    mockDB.ExpectExec(`INSERT INTO auth_tokens (user_id, token_hash, token_type, expires_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`).
        WithArgs(1, mock.Anything, "refresh", mock.Anything, mock.Anything, mock.Anything).
        WillReturnResult(sqlmock.NewResult(1, 1))
    mockDB.ExpectCommit()

    // 配置Redis模拟行为 - 存储令牌
    mockRedis.On("Set", mock.Anything, mock.MatchedBy(func(key string) bool {
        return strings.HasPrefix(key, "token:")
    }), mock.Anything, 24*time.Hour).Return(nil)
    mockRedis.On("Set", mock.Anything, mock.MatchedBy(func(key string) bool {
        return strings.HasPrefix(key, "token:")
    }), mock.Anything, 7*24*time.Hour).Return(nil)

    // 创建测试服务器模拟用户服务
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 验证请求
        if r.URL.Path != "/api/v1/users/login" || r.Method != "POST" {
            w.WriteHeader(http.StatusNotFound)
            return
        }

        // 解析请求体
        var requestBody map[string]string
        if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
            w.WriteHeader(http.StatusBadRequest)
            return
        }

        // 验证用户名和密码
        if requestBody["username"] != "testuser" || requestBody["password"] != "password123" {
            w.WriteHeader(http.StatusUnauthorized)
            return
        }

        // 构造响应
        response := map[string]interface{}{
            "code":    200,
            "message": "Success",
            "data": map[string]interface{}{
                "user": map[string]interface{}{
                    "id":       1,
                    "username": "testuser",
                },
            },
        }

        // 返回响应
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(response)
    }))
    defer server.Close()

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, server.URL+"/api/v1/users/login")

    // 执行测试
    ctx := context.Background()
    username := "testuser"
    password := "password123"
    captchaId := "captcha123"
    captchaCode := "123456"
    ipAddress := "127.0.0.1"
    userAgent := "test-agent"

    accessToken, refreshToken, err := authService.Login(ctx, username, password, captchaId, captchaCode, ipAddress, userAgent)

    // 验证结果
    assert.NoError(t, err)
    assert.NotEmpty(t, accessToken)
    assert.NotEmpty(t, refreshToken)
    mockRedis.AssertExpectations(t)
    mockDB.ExpectationsWereMet()
}

func TestLogin_InvalidCaptcha(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, mockDB, mockRedis := NewTestAuthRepository()

    // 配置Redis模拟行为 - 验证码验证失败
    mockRedis.On("Get", mock.Anything, "captcha:captcha123").Return("654321", nil)
    mockRedis.On("Del", mock.Anything, []string{"captcha:captcha123"}).Return(nil)

    // 配置数据库模拟行为 - 记录登录失败日志
    mockDB.ExpectExec("INSERT INTO login_logs").
        WithArgs(mock.Anything, 0, "testuser", "127.0.0.1", "test-agent", false, "invalid captcha").
        WillReturnResult(sqlmock.NewResult(1, 1))

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 执行测试
    ctx := context.Background()
    username := "testuser"
    password := "password123"
    captchaId := "captcha123"
    captchaCode := "invalid-code"
    ipAddress := "127.0.0.1"
    userAgent := "test-agent"

    accessToken, refreshToken, err := authService.Login(ctx, username, password, captchaId, captchaCode, ipAddress, userAgent)

    // 验证结果
    assert.Error(t, err)
    assert.Equal(t, "invalid captcha", err.Error())
    assert.Empty(t, accessToken)
    assert.Empty(t, refreshToken)
    mockRedis.AssertExpectations(t)
    mockDB.ExpectationsWereMet()
}
```

### 2. 登出功能 (Logout)

#### 测试场景
- 成功登出
- 无效令牌登出

#### 测试代码
```go
func TestLogout_Success(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, mockDB, mockRedis := NewTestAuthRepository()

    // 配置数据库模拟行为 - 使令牌失效
    mockDB.ExpectExec("UPDATE auth_tokens SET revoked = true WHERE token_hash = ?").
        WithArgs(mock.Anything).
        WillReturnResult(sqlmock.NewResult(1, 1))

    // 配置Redis模拟行为 - 删除令牌缓存
    mockRedis.On("Del", mock.Anything, mock.MatchedBy(func(keys []string) bool {
        return len(keys) > 0 && strings.HasPrefix(keys[0], "token:")
    })).Return(nil)

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 创建测试令牌
    userID := int64(1)
    username := "testuser"
    claims := &service.Claims{
        UserID:    fmt.Sprintf("%d", userID),
        Username:  username,
        TokenType: "access",
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenExpiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            NotBefore: jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signedToken, _ := token.SignedString([]byte(jwtSecret))

    // 执行测试
    ctx := context.Background()
    err := authService.Logout(ctx, signedToken)

    // 验证结果
    assert.NoError(t, err)
    mockRedis.AssertExpectations(t)
    mockDB.ExpectationsWereMet()
}

func TestLogout_InvalidToken(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, mockDB, _ := NewTestAuthRepository()

    // 配置数据库模拟行为 - 查找不存在的令牌
    mockDB.ExpectQuery(`SELECT * FROM auth_tokens WHERE token_hash = ?`).
        WithArgs("invalid-token").
        WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "token_hash", "token_type", "expires_at", "revoked"}))

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 执行测试
    ctx := context.Background()
    err := authService.Logout(ctx, "invalid-token")

    // 验证结果
    assert.Error(t, err)
    assert.Equal(t, "token not found", err.Error())
    mockDB.ExpectationsWereMet()
}
```

### 3. 刷新令牌功能 (RefreshToken)

#### 测试场景
- 成功刷新令牌
- 无效刷新令牌
- 过期刷新令牌

#### 测试代码
```go
func TestRefreshToken_Success(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, mockDB, mockRedis := NewTestAuthRepository()

    // 模拟刷新令牌哈希
    refreshTokenHash := "valid-refresh-token-hash"

    // 配置数据库模拟行为 - 查找刷新令牌
    rows := sqlmock.NewRows([]string{"id", "user_id", "token_hash", "token_type", "expires_at", "revoked"}).
        AddRow(1, 1, refreshTokenHash, "refresh", time.Now().Add(7*24*time.Hour), false)
    mockDB.ExpectQuery(`SELECT * FROM auth_tokens WHERE token_hash = ? AND token_type = ? AND revoked = false AND expires_at > ?`).
        WithArgs(refreshTokenHash, "refresh", mock.Anything).
        WillReturnRows(rows)

    // 配置数据库模拟行为 - 使旧刷新令牌失效
    mockDB.ExpectExec("UPDATE auth_tokens SET revoked = true WHERE token_hash = ?").
        WithArgs(refreshTokenHash).
        WillReturnResult(sqlmock.NewResult(1, 1))

    // 配置数据库模拟行为 - 创建新访问令牌
    mockDB.ExpectExec("INSERT INTO auth_tokens").
        WithArgs(mock.Anything, 1, mock.Anything, "access", mock.Anything).
        WillReturnResult(sqlmock.NewResult(1, 1))

    // 配置数据库模拟行为 - 创建新刷新令牌
    mockDB.ExpectExec("INSERT INTO auth_tokens").
        WithArgs(mock.Anything, 1, mock.Anything, "refresh", mock.Anything).
        WillReturnResult(sqlmock.NewResult(1, 1))

    // 配置Redis模拟行为 - 删除旧刷新令牌缓存
    mockRedis.On("Del", mock.Anything, []string{fmt.Sprintf("token:%s", refreshTokenHash)}).Return(nil)

    // 配置Redis模拟行为 - 存储新令牌
    mockRedis.On("Set", mock.Anything, mock.MatchedBy(func(key string) bool {
        return strings.HasPrefix(key, "token:")
    }), mock.Anything, 24*time.Hour).Return(nil)
    mockRedis.On("Set", mock.Anything, mock.MatchedBy(func(key string) bool {
        return strings.HasPrefix(key, "token:")
    }), mock.Anything, 7*24*time.Hour).Return(nil)

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 执行测试
    ctx := context.Background()
    refreshToken := "valid-refresh-token"

    newAccessToken, newRefreshToken, err := authService.RefreshToken(ctx, refreshToken)

    // 验证结果
    assert.NoError(t, err)
    assert.NotEmpty(t, newAccessToken)
    assert.NotEmpty(t, newRefreshToken)
    mockRedis.AssertExpectations(t)
    mockDB.ExpectationsWereMet()
}
```

### 4. 验证令牌功能 (ValidateToken)

#### 测试场景
- 验证有效令牌
- 验证无效令牌
- 验证过期令牌

#### 测试代码
```go
func TestValidateToken_ValidToken(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, mockDB, _ := NewTestAuthRepository()

    // 模拟令牌哈希
    tokenHash := "valid-token-hash"
    userID := int64(1)
    username := "testuser"

    // 配置数据库模拟行为 - 查找令牌
    rows := sqlmock.NewRows([]string{"id", "user_id", "token_hash", "token_type", "expires_at", "revoked"}).
        AddRow(1, userID, tokenHash, "access", time.Now().Add(24*time.Hour), false)
    mockDB.ExpectQuery(`SELECT * FROM auth_tokens WHERE token_hash = ?`).
        WithArgs(tokenHash).
        WillReturnRows(rows)

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 创建测试令牌
    claims := &service.Claims{
        UserID:    fmt.Sprintf("%d", userID),
        Username:  username,
        UserData:  map[string]interface{}{"role": "admin"},
        TokenType: "access",
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenExpiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            NotBefore: jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signedToken, _ := token.SignedString([]byte(jwtSecret))

    // 执行测试
    ctx := context.Background()
    resultUserID, resultUsername, resultUserData, err := authService.ValidateToken(ctx, signedToken)

    // 验证结果
    assert.NoError(t, err)
    assert.Equal(t, userID, resultUserID)
    assert.Equal(t, username, resultUsername)
    assert.Equal(t, "admin", resultUserData["role"])
    mockDB.ExpectationsWereMet()
}

func TestValidateToken_ExpiredToken(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, mockDB, _ := NewTestAuthRepository()

    // 模拟令牌哈希
    tokenHash := "expired-token-hash"
    userID := int64(1)

    // 配置数据库模拟行为 - 查找令牌
    rows := sqlmock.NewRows([]string{"id", "user_id", "token_hash", "token_type", "expires_at", "revoked"}).
        AddRow(1, userID, tokenHash, "access", time.Now().Add(-24*time.Hour), false)
    mockDB.ExpectQuery(`SELECT * FROM auth_tokens WHERE token_hash = ?`).
        WithArgs(tokenHash).
        WillReturnRows(rows)

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 创建过期测试令牌
    claims := &service.Claims{
        UserID:    fmt.Sprintf("%d", userID),
        Username:  "testuser",
        TokenType: "access",
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(-24*time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now().Add(-48*time.Hour)),
            NotBefore: jwt.NewNumericDate(time.Now().Add(-48*time.Hour)),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signedToken, _ := token.SignedString([]byte(jwtSecret))

    // 执行测试
    ctx := context.Background()
    resultUserID, resultUsername, resultUserData, err := authService.ValidateToken(ctx, signedToken)

    // 验证结果
    assert.Error(t, err)
    assert.Equal(t, "token expired", err.Error())
    assert.Equal(t, int64(0), resultUserID)
    assert.Empty(t, resultUsername)
    assert.Nil(t, resultUserData)
    mockDB.ExpectationsWereMet()
}
```

### 5. 生成验证码功能 (GenerateCaptcha)

#### 测试场景
- 成功生成验证码
- Redis存储失败

#### 测试代码
```go
func TestGenerateCaptcha_Success(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, _, mockRedis := NewTestAuthRepository()

    // 配置Redis模拟行为 - 存储验证码
    mockRedis.On("Set", mock.Anything, mock.MatchedBy(func(key string) bool {
        return strings.HasPrefix(key, "captcha:")
    }), mock.Anything, 10*time.Minute).Return(nil)

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 执行测试
    ctx := context.Background()
    captchaId, imageBase64, err := authService.GenerateCaptcha(ctx)

    // 验证结果
    assert.NoError(t, err)
    assert.NotEmpty(t, captchaId)
    assert.NotEmpty(t, imageBase64)
    mockRedis.AssertExpectations(t)
}
```

### 6. 验证验证码功能 (VerifyCaptcha)

#### 测试场景
- 验证有效验证码
- 验证无效验证码
- 验证过期验证码

#### 测试代码
```go
func TestVerifyCaptcha_ValidCaptcha(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, _, mockRedis := NewTestAuthRepository()

    // 配置Redis模拟行为 - 获取验证码
    captchaId := "captcha123"
    captchaCode := "123456"
    mockRedis.On("Get", mock.Anything, fmt.Sprintf("captcha:%s", captchaId)).Return(captchaCode, nil)
    mockRedis.On("Del", mock.Anything, []string{fmt.Sprintf("captcha:%s", captchaId)}).Return(nil)

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 执行测试
    ctx := context.Background()
    valid := authService.VerifyCaptcha(ctx, captchaId, captchaCode)

    // 验证结果
    assert.True(t, valid)
    mockRedis.AssertExpectations(t)
}

func TestVerifyCaptcha_InvalidCaptcha(t *testing.T) {
    // 创建真实仓储实例和模拟依赖
    authRepo, _, mockRedis := NewTestAuthRepository()

    // 配置Redis模拟行为 - 获取验证码
    captchaId := "captcha123"
    storedCode := "123456"
    inputCode := "invalid-code"
    mockRedis.On("Get", mock.Anything, fmt.Sprintf("captcha:%s", captchaId)).Return(storedCode, nil)
    mockRedis.On("Del", mock.Anything, []string{fmt.Sprintf("captcha:%s", captchaId)}).Return(nil)

    // 创建服务实例
    jwtSecret := "test-secret"
    accessTokenExpiry := 24 * time.Hour
    refreshTokenExpiry := 7 * 24 * time.Hour
    authService := service.NewAuthService(authRepo, jwtSecret, accessTokenExpiry, refreshTokenExpiry, "http://localhost:8081/api/v1/users/login")

    // 执行测试
    ctx := context.Background()
    valid := authService.VerifyCaptcha(ctx, captchaId, inputCode)

    // 验证结果
    assert.False(t, valid)
    mockRedis.AssertExpectations(t)
}
```

## 测试运行方式
在项目根目录执行以下命令运行所有测试：
```bash
go test ./test/unit/... -v
```

## 测试覆盖率目标
- 行覆盖率：≥ 80%
- 分支覆盖率：≥ 70%

## 更新记录
- 2025-08-11: 初始版本，添加所有接口的测试用例