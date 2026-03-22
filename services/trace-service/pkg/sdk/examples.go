package sdk

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// 这个文件包含了SDK的使用示例

// ExampleBasicUsage 基础使用示例
func ExampleBasicUsage() {
	// 1. 创建追踪客户端
	config := DefaultConfig()
	config.JWTToken = "your-jwt-token" // 设置认证token
	config.Debug = true                // 开启调试模式

	client := NewTraceClient("user-service", "http://localhost:8097", config)
	defer client.Close()

	// 2. 开始追踪
	trace := client.StartTrace("getUserById")
	defer trace.Finish()

	// 3. 设置追踪标签
	trace.SetTag("user.id", "12345")
	trace.SetTag("version", "1.0.0")

	// 4. 创建子跨度
	span := trace.StartSpan("validatePermission")
	span.SetTag("permission", "read")
	span.Finish()

	// 5. 添加事件
	trace.AddEvent("cache_miss", map[string]interface{}{
		"key": "user:12345",
		"ttl": 3600,
	})

	fmt.Println("Basic tracing completed")
}

// ExampleWithContext 使用上下文的示例
func ExampleWithContext() {
	client := NewTraceClient("order-service", "http://localhost:8097", DefaultConfig())
	defer client.Close()

	ctx := context.Background()

	// 开始追踪并获取上下文
	trace := client.StartTrace("processOrder")
	ctx = trace.Context(ctx)

	// 在函数中使用
	processPayment(ctx, client)
	updateInventory(ctx, client)

	trace.Finish()
}

func processPayment(ctx context.Context, client *TraceClient) {
	span, spanCtx := StartSpanFromContext(ctx, client, "processPayment")
	defer span.Finish()

	span.SetTag("payment.method", "credit_card")
	span.SetTag("amount", 99.99)

	// 模拟处理时间
	time.Sleep(100 * time.Millisecond)

	// 添加事件
	span.AddEvent("payment_gateway_call", map[string]interface{}{
		"gateway": "stripe",
		"status":  "success",
	})

	// 继续创建子跨度
	validateCard(spanCtx, client)
}

func validateCard(ctx context.Context, client *TraceClient) {
	span, _ := StartSpanFromContext(ctx, client, "validateCard")
	defer span.Finish()

	span.SetTag("card.type", "visa")
	span.SetTag("card.last4", "1234")

	// 模拟验证
	time.Sleep(50 * time.Millisecond)
}

func updateInventory(ctx context.Context, client *TraceClient) {
	span, _ := StartSpanFromContext(ctx, client, "updateInventory")
	defer span.Finish()

	span.SetTag("product.id", "prod-123")
	span.SetTag("quantity", 1)

	// 模拟数据库操作
	time.Sleep(30 * time.Millisecond)
}

// ExampleGinMiddleware Gin中间件集成示例
func ExampleGinMiddleware() {
	// 创建追踪客户端
	client := NewTraceClient("api-service", "http://localhost:8097", DefaultConfig())

	// 创建Gin应用
	r := gin.Default()

	// 添加追踪中间件
	r.Use(GinMiddleware(client))

	// 定义路由
	r.GET("/users/:id", func(c *gin.Context) {
		// 从上下文获取当前跨度
		if span, ok := SpanFromContext(c.Request.Context()); ok {
			span.SetTag("user.id", c.Param("id"))
			span.AddEvent("handler_started", map[string]interface{}{
				"route": "/users/:id",
			})
		}

		// 创建子操作
		span := StartSpanFromGinContext(c, client, "database_query")
		span.SetTag("query", "SELECT * FROM users WHERE id = ?")
		time.Sleep(20 * time.Millisecond) // 模拟数据库查询
		span.Finish()

		c.JSON(200, gin.H{
			"id":   c.Param("id"),
			"name": "John Doe",
		})
	})

	// 启动服务器
	r.Run(":8080")
}

// ExampleHTTPClient HTTP客户端追踪示例
func ExampleHTTPClient() {
	client := NewTraceClient("github.com/flydf2/edu-plat/services/gateway-service", "http://localhost:8097", DefaultConfig())
	defer client.Close()

	// 创建带追踪的HTTP客户端
	httpClient := &http.Client{
		Transport: HTTPClientMiddleware(client)(http.DefaultTransport),
		Timeout:   time.Second * 30,
	}

	// 开始追踪
	trace := client.StartTrace("external_api_call")
	ctx := trace.Context(context.Background())

	// 创建请求
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.example.com/users", nil)

	// 发送请求（会自动创建跨度）
	resp, err := httpClient.Do(req)
	if err != nil {
		trace.SetError(err)
	} else {
		defer resp.Body.Close()
		trace.SetTag("http.status_code", resp.StatusCode)
	}

	trace.Finish()
}

// ExampleErrorHandling 错误处理示例
func ExampleErrorHandling() {
	client := NewTraceClient("payment-service", "http://localhost:8097", DefaultConfig())
	defer client.Close()

	trace := client.StartTrace("processRefund")
	defer trace.Finish()

	span := trace.StartSpan("validateRefund")

	// 模拟错误
	err := fmt.Errorf("insufficient funds")
	if err != nil {
		span.SetError(err)
		span.SetTag("error.code", "INSUFFICIENT_FUNDS")
		span.AddEvent("validation_failed", map[string]interface{}{
			"reason": "insufficient funds",
			"amount": 100.00,
		})
	}

	span.Finish()

	// 追踪也会记录错误
	trace.SetError(err)
}

// ExampleWrapFunction 函数包装示例
func ExampleWrapFunction() {
	client := NewTraceClient("business-service", "http://localhost:8097", DefaultConfig())
	defer client.Close()

	ctx := context.Background()

	// 使用包装函数自动创建跨度
	err := WrapFunction(ctx, client, "businessLogic", func(ctx context.Context) error {
		// 在这里执行业务逻辑
		time.Sleep(100 * time.Millisecond)

		// 可以访问当前跨度
		SetTagToCurrentSpan(ctx, "operation.type", "calculation")
		LogToCurrentSpan(ctx, "info", "calculation completed", map[string]interface{}{
			"result": 42,
		})

		return nil
	})

	if err != nil {
		fmt.Printf("Business logic failed: %v\n", err)
	}
}

// ExampleAdvancedUsage 高级使用示例
func ExampleAdvancedUsage() {
	// 自定义配置
	config := &Config{
		BatchSize:    50,
		BatchTimeout: time.Second * 3,
		SamplingRate: 0.1, // 10%采样率
		EnableRetry:  true,
		MaxRetries:   5,
		Debug:        false,
		JWTToken:     "your-jwt-token",
	}

	client := NewTraceClient("analytics-service", "http://localhost:8097", config)
	defer client.Close()

	// 创建复杂的追踪链
	trace := client.StartTrace("analyzeUserBehavior")
	trace.SetTags(map[string]interface{}{
		"user.id":    "user-12345",
		"session.id": "session-67890",
		"version":    "2.1.0",
	})

	// 并行处理
	// ctx := trace.Context(context.Background())

	// 数据收集
	dataSpan := trace.StartSpan("collectData")
	go func() {
		defer dataSpan.Finish()
		time.Sleep(200 * time.Millisecond)
		dataSpan.SetTag("data.sources", 3)
		dataSpan.AddEvent("data_collected", map[string]interface{}{
			"records": 1500,
		})
	}()

	// 数据处理
	processSpan := trace.StartSpan("processData")
	go func() {
		defer processSpan.Finish()
		time.Sleep(150 * time.Millisecond)
		processSpan.SetTag("algorithm", "ml_clustering")
	}()

	// 等待处理完成
	time.Sleep(300 * time.Millisecond)

	// 生成报告
	reportSpan := trace.StartSpan("generateReport")
	reportSpan.SetTag("format", "json")
	reportSpan.Finish()

	trace.Finish()
}

// ExampleConfiguration 配置示例
func ExampleConfiguration() {
	// 生产环境配置
	prodConfig := &Config{
		BatchSize:     200,
		BatchTimeout:  time.Second * 5,
		FlushInterval: time.Second * 30,
		SamplingRate:  0.01, // 1%采样率
		EnableRetry:   true,
		MaxRetries:    3,
		RetryInterval: time.Second * 2,
		Debug:         false,
		Timeout:       time.Second * 10,
		JWTToken:      "production-jwt-token",
	}

	// 开发环境配置
	devConfig := &Config{
		BatchSize:     10,
		BatchTimeout:  time.Second * 1,
		FlushInterval: time.Second * 5,
		SamplingRate:  1.0, // 100%采样率
		EnableRetry:   false,
		Debug:         true,
		Timeout:       time.Second * 30,
		JWTToken:      "development-jwt-token",
	}

	// 根据环境选择配置
	var config *Config
	if isProduction() {
		config = prodConfig
	} else {
		config = devConfig
	}

	client := NewTraceClient("example-service", "http://localhost:8097", config)
	defer client.Close()

	// 使用客户端...
}

func isProduction() bool {
	// 实际实现中可以检查环境变量
	return false
}
