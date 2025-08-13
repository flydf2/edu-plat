#!/bin/bash

# 创建mocks目录（如果不存在）
mkdir -p /System/Volumes/Data/webcode/service-edt-plat/services/order-service/test/unit/mocks

# 生成OrderService模拟对象
go install github.com/golang/mock/mockgen@v1.4.4
mockgen -source=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/internal/service/order_service.go -destination=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/test/unit/mocks/mock_service.go -package=mocks

# 生成Logger模拟对象
mockgen -source=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/pkg/logger/logger.go -destination=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/test/unit/mocks/mock_logger.go -package=mocks

# 生成OrderRepository模拟对象
mockgen -source=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/internal/repository/order_repository.go -destination=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/test/unit/mocks/mock_order_repository.go -package=mocks

# 生成OrderItemRepository模拟对象
mockgen -source=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/internal/repository/order_item_repository.go -destination=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/test/unit/mocks/mock_order_item_repository.go -package=mocks

# 生成RefundRepository模拟对象
mockgen -source=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/internal/repository/refund_repository.go -destination=/System/Volumes/Data/webcode/service-edt-plat/services/order-service/test/unit/mocks/mock_refund_repository.go -package=mocks

chmod +x /System/Volumes/Data/webcode/service-edt-plat/services/order-service/test/unit/mocks/generate_mocks.sh

echo "Mock objects generated successfully!"