#!/bin/bash

# 批量修复所有服务代码格式的脚本

echo "开始批量修复所有服务的代码格式..."

# 定义所有服务列表
SERVICES=(
    "gateway-service"
    "user-service"
    "course-service"
    "auth-service"
    "file-service"
    "like-service"
    "collect-service"
    "comment-service"
    "message-service"
    "news-service"
    "notice-service"
    "order-service"
    "payment-service"
    "relation-service"
    "reminder-service"
    "task-service"
)

# 为每个服务修复代码格式
for service in "${SERVICES[@]}"; do
    echo "正在处理 $service..."
    
    # 1. 修复config.go中的格式
    if [ -f "services/$service/internal/config/config.go" ]; then
        echo "  - 修复 config.go 格式..."
        
        # 修复Config结构体中的字段对齐
        sed -i '' 's/	Database       DatabaseConfig       `yaml:"database" mapstructure:"database"`/	Database     DatabaseConfig     `yaml:"database" mapstructure:"database"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	Server         ServerConfig         `yaml:"server" mapstructure:"server"`/	Server       ServerConfig       `yaml:"server" mapstructure:"server"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	Upstream       UpstreamConfig       `yaml:"upstream" mapstructure:"upstream"`/	Upstream     UpstreamConfig     `yaml:"upstream" mapstructure:"upstream"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	LoadBalancer   LoadBalancerConfig   `yaml:"load_balancer" mapstructure:"load_balancer"`/	LoadBalancer LoadBalancerConfig `yaml:"load_balancer" mapstructure:"load_balancer"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	RateLimit      RateLimitConfig      `yaml:"rate_limit" mapstructure:"rate_limit"`/	RateLimit    RateLimitConfig    `yaml:"rate_limit" mapstructure:"rate_limit"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	JWT            JWTConfig            `yaml:"jwt" mapstructure:"jwt"`/	JWT          JWTConfig          `yaml:"jwt" mapstructure:"jwt"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	Redis          RedisConfig          `yaml:"redis" mapstructure:"redis"`/	Redis        RedisConfig        `yaml:"redis" mapstructure:"redis"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	Log            LogConfig            `yaml:"log" mapstructure:"log"`/	Log          LogConfig          `yaml:"log" mapstructure:"log"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	CORS           CORSConfig           `yaml:"cors" mapstructure:"cors"`/	CORS         CORSConfig         `yaml:"cors" mapstructure:"cors"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	HealthCheck    HealthCheckConfig    `yaml:"health_check" mapstructure:"health_check"`/	HealthCheck  HealthCheckConfig  `yaml:"health_check" mapstructure:"health_check"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	Monitoring     MonitoringConfig     `yaml:"monitoring" mapstructure:"monitoring"`/	Monitoring   MonitoringConfig   `yaml:"monitoring" mapstructure:"monitoring"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	Payment        PaymentConfig        `yaml:"payment" mapstructure:"payment"`/	Payment      PaymentConfig      `yaml:"payment" mapstructure:"payment"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	FileStorage    FileStorageConfig    `yaml:"file_storage" mapstructure:"file_storage"`/	FileStorage  FileStorageConfig  `yaml:"file_storage" mapstructure:"file_storage"`/g' "services/$service/internal/config/config.go"
        sed -i '' 's/	Tracing        TracingConfig        `yaml:"tracing" mapstructure:"tracing"`/	Tracing      TracingConfig      `yaml:"tracing" mapstructure:"tracing"`/g' "services/$service/internal/config/config.go"
        
        echo "  ✓ $service config.go 格式修复完成"
    fi
    
    # 2. 修复middleware/tracing.go中的格式
    if [ -f "services/$service/internal/middleware/tracing.go" ]; then
        echo "  - 修复 tracing.go 格式..."
        
        # 修复sdkConfig结构体中的字段对齐
        sed -i '' 's/		BatchSize:     config.BatchSize,/		BatchSize:    config.BatchSize,/g' "services/$service/internal/middleware/tracing.go"
        sed -i '' 's/		BatchTimeout:  config.BatchTimeout,/		BatchTimeout: config.BatchTimeout,/g' "services/$service/internal/middleware/tracing.go"
        sed -i '' 's/		SamplingRate:  config.SamplingRate,/		SamplingRate: config.SamplingRate,/g' "services/$service/internal/middleware/tracing.go"
        sed -i '' 's/		EnableRetry:   config.EnableRetry,/		EnableRetry:  config.EnableRetry,/g' "services/$service/internal/middleware/tracing.go"
        sed -i '' 's/		JWTToken:      config.JWTToken,/		JWTToken:     config.JWTToken,/g' "services/$service/internal/middleware/tracing.go"
        sed -i '' 's/		Debug:         config.Debug,/		Debug:        config.Debug,/g' "services/$service/internal/middleware/tracing.go"
        
        echo "  ✓ $service tracing.go 格式修复完成"
    fi
    
    echo "  ✓ $service 处理完成"
    echo ""
done

echo "🎉 所有服务的代码格式修复完成！"
echo ""
echo "修复内容包括："
echo "1. Config结构体中的字段对齐"
echo "2. sdkConfig结构体中的字段对齐"
echo "3. 保持代码风格一致性"
