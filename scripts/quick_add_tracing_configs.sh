#!/bin/bash

# 快速为剩余服务添加TracingConfig结构体的脚本

echo "快速为剩余服务添加TracingConfig结构体..."

# 定义剩余的服务列表
SERVICES=(
    "notice-service"
    "order-service"
    "payment-service"
    "relation-service"
    "reminder-service"
    "task-service"
)

# 为每个服务添加TracingConfig
for service in "${SERVICES[@]}"; do
    echo "正在处理 $service..."
    
    if [ -f "services/$service/internal/config/config.go" ]; then
        echo "  - 更新 config.go..."
        
        # 在文件末尾的func LoadConfig之前添加TracingConfig
        sed -i '' '/func LoadConfig/i\
\
// TracingConfig 追踪配置\
type TracingConfig struct {\
	Enabled      bool    `yaml:"enabled" mapstructure:"enabled"`\
	ServiceName  string  `yaml:"service_name" mapstructure:"service_name"`\
	TraceService string  `yaml:"trace_service" mapstructure:"trace_service"`\
	SamplingRate float64 `yaml:"sampling_rate" mapstructure:"sampling_rate"`\
	BatchSize    int     `yaml:"batch_size" mapstructure:"batch_size"`\
	BatchTimeout string  `yaml:"batch_timeout" mapstructure:"batch_timeout"`\
	EnableRetry  bool    `yaml:"enable_retry" mapstructure:"enable_retry"`\
	JWTToken     string  `yaml:"jwt_token" mapstructure:"jwt_token"`\
	Debug        bool    `yaml:"debug" mapstructure:"debug"`\
}\
' "services/$service/internal/config/config.go"
        
        echo "  ✓ $service config.go 更新完成"
    else
        echo "  ⚠️  $service 的 config.go 文件不存在，跳过"
    fi
done

echo ""
echo "所有服务的TracingConfig结构体添加完成！"
