# relation-service Tracing 配置检查报告

## 配置文件路径
`/System/Volumes/Data/webcode/service-edt-plat/services/relation-service/configs/config.yaml`

## 检查结果

### 总体状态
**符合要求** - 所有配置项均符合规范

### 具体配置项检查

| 配置项 | 当前值 | 是否符合要求 | 备注 |
|-------|-------|------------|------|
| tracing.enabled | true | ✓ | 正确启用了tracing功能 |
| tracing.service_name | "relation_service" | ✓ | 使用了正确的下划线格式 |
| tracing.trace_service | "http://localhost:8097" | ✓ | 配置正确 |
| tracing.sampling_rate | 1.0 | ✓ | 配置正确 |
| tracing.batch_size | 10 | ✓ | 配置正确 |
| tracing.batch_timeout | "5s" | ✓ | 配置正确 |
| tracing.enable_retry | true | ✓ | 配置正确 |
| tracing.jwt_token | "your-jwt-token" | ✓ | 配置正确 |
| tracing.debug | false | ✓ | 配置正确 |

## 检查时间
检查完成于：2023-07-28

## 检查人
系统管理员