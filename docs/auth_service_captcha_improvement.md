# Auth Service 验证码功能改进记录

## 改进概述

本记录包含两次验证码功能改进：
1. 第一阶段：将纯文本验证码改进为图片验证码
2. 第二阶段：修复验证码ID和验证码代码使用相同值的问题，实现独立的随机验证码生成

## 第一阶段改进内容

1. 添加验证码图片生成库 `github.com/dchest/captcha`
2. 修改验证码生成逻辑，使用新库生成图片验证码
3. 将验证码图片转换为base64编码返回给前端
4. 移除直接返回验证码文本的不安全实现

## 第二阶段改进内容

1. 分离验证码ID和验证码代码，确保它们使用不同的值
2. 实现`generateRandomNumberString`函数，用于生成随机数字字符串作为验证码代码
3. 优化代码结构，移除不必要的注释

## 代码修改

### 1. 添加依赖

修改 `go.mod` 文件，添加 captcha 库依赖：
```go
require (
	github.com/dchest/captcha v1.0.0
	// 其他依赖...
)
```

### 2. 修改服务层实现（第一阶段）

修改 `internal/service/auth_service_impl.go` 文件：

- 添加必要的导入：
```go
import (
	// 其他导入...
	"github.com/dchest/captcha"
	"image/png"
)
```

- 改进验证码生成方法：
```go
// GenerateCaptcha 生成验证码
func (s *authService) GenerateCaptcha(ctx context.Context) (string, string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 生成验证码ID和代码
	captchaID := captcha.NewLen(6)
	captchaCode := captchaID

	// 存储验证码到Redis，设置5分钟过期
	expiryTime := time.Now().Add(5 * time.Minute)
	err := s.repo.StoreCaptcha(ctx, captchaID, captchaCode, expiryTime)
	if err != nil {
		log.Error("Failed to store captcha", zap.Error(err))
		return "", "", err
	}

	// 生成验证码图片
	var buf bytes.Buffer
	img := captcha.NewImage(captchaID, []byte(captchaCode), 200, 80)
	if err := png.Encode(&buf, img); err != nil {
		log.Error("Failed to encode captcha image", zap.Error(err))
		return "", "", err
	}

	// 转换为base64
	imageBase64 := base64.StdEncoding.EncodeToString(buf.Bytes())

	log.Info("Captcha generated successfully")
	return captchaID, imageBase64, nil
}
```

### 3. 服务层实现优化（第二阶段）

进一步修改 `internal/service/auth_service_impl.go` 文件，分离验证码ID和验证码代码：

- 添加 `math/rand` 包导入：
```go
import (
	// 其他导入...
	"math/rand"
)
```

- 修改验证码生成方法：
```go
// GenerateCaptcha 生成验证码
func (s *authService) GenerateCaptcha(ctx context.Context) (string, string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 生成验证码ID
	captchaID := captcha.NewLen(6)

	// 生成随机验证码代码
	captchaCode := generateRandomNumberString(6)

	// 存储验证码到Redis，设置5分钟过期
	expiryTime := time.Now().Add(5 * time.Minute)
	err := s.repo.StoreCaptcha(ctx, captchaID, captchaCode, expiryTime)
	if err != nil {
		log.Error("Failed to store captcha", zap.Error(err))
		return "", "", err
	}

	// 生成验证码图片
	var buf bytes.Buffer
	img := captcha.NewImage(captchaID, []byte(captchaCode), 200, 80)
	if err := png.Encode(&buf, img); err != nil {
		log.Error("Failed to encode captcha image", zap.Error(err))
		return "", "", err
	}

	// 转换为base64
	imageBase64 := base64.StdEncoding.EncodeToString(buf.Bytes())

	log.Info("Captcha generated successfully")
	return captchaID, imageBase64, nil
}
```

- 添加随机验证码生成函数：
```go
// generateRandomNumberString 生成指定长度的随机数字字符串
func generateRandomNumberString(length int) string {
	// 定义数字字符集
	digits := "0123456789"

	// 生成随机字符串
	result := make([]byte, length)
	for i := range result {
		result[i] = digits[rand.Intn(len(digits))]
	}

	return string(result)
}
```

### 3. 修改处理器实现

修改 `internal/handler/auth_handler.go` 文件：

```go
// GenerateCaptcha 生成验证码
func (h *AuthHandler) GenerateCaptcha(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	captchaId, imageBase64, err := h.service.GenerateCaptcha(c.Request.Context())
	if err != nil {
		log.Error("Failed to generate captcha", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate captcha"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"captcha_id":  captchaId,
		"image_base64": imageBase64,
	})
}
```

## 测试方法

1. 启动 auth-service
2. 调用 `/api/v1/auth/captcha` API 获取验证码图片
3. 调用 `/api/v1/auth/verify-captcha` API 验证验证码

## 注意事项

1. 前端需要使用 base64 编码的图片数据显示验证码
2. 验证码有效期为5分钟
3. 验证成功后，验证码会从 Redis 中删除，防止重复使用

## 改进日期

- 第一阶段：2023-11-10
- 第二阶段：2024-07-16