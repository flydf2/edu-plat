#!/bin/bash

# 为剩余服务集成追踪中间件到main.go的脚本

echo "开始为剩余服务集成追踪中间件到main.go..."

# 定义剩余的服务列表
SERVICES=(
    "notice-service"
    "order-service"
    "payment-service"
    "relation-service"
    "reminder-service"
    "task-service"
)

# 为每个服务集成追踪中间件
for service in "${SERVICES[@]}"; do
    echo "正在处理 $service..."
    
    if [ -f "services/$service/cmd/http/main.go" ]; then
        echo "  - 更新 main.go..."
        
        # 添加middleware导入
        sed -i '' '/import (/a\
	"internal/middleware"\
' "services/$service/cmd/http/main.go"
        
        # 在router.Use之前添加追踪中间件初始化
        sed -i '' '/router.Use(/i\
	// 初始化追踪中间件\
	tracingMiddleware := middleware.NewTracingMiddleware(conf.Tracing)\
\
' "services/$service/cmd/http/main.go"
        
        # 在router.Use之后添加追踪中间件
        sed -i '' '/router.Use(/a\
	// 添加追踪中间件\
	if conf.Tracing.Enabled {\
		router.Use(tracingMiddleware.Trace())\
	}\
' "services/$service/cmd/http/main.go"
        
        echo "  ✓ $service main.go 更新完成"
    else
        echo "  ⚠️  $service 的 main.go 文件不存在，跳过"
    fi
done

echo ""
echo "所有服务的追踪中间件集成完成！"
echo ""
echo "现在所有服务都已经集成了trace功能！"
echo "接下来可以："
echo "1. 测试每个服务的追踪功能"
echo "2. 验证trace数据是否正确发送到trace-service"
echo "3. 检查分布式追踪链路是否完整"
