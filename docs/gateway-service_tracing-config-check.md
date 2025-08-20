# Gateway Service Tracing Configuration Check

## Configuration File Location
`/System/Volumes/Data/webcode/service-edt-plat/services/gateway-service/configs/config.yaml`

## Current Tracing Configuration
```yaml
tracing:
  enabled: true
  service_name: "gateway-service"
  trace_service: "http://localhost:8097"
  sampling_rate: 1.0
  batch_size: 10
  batch_timeout: "5s"
  enable_retry: true
  jwt_token: ""
  debug: false
```

## Configuration Analysis
- `enabled`: true ✓ (符合要求)
- `service_name`: "gateway-service" ✗ (不符合要求，应为 "gateway_service")
- `trace_service`: "http://localhost:8097" ✓ (符合要求)
- `sampling_rate`: 1.0 ✓ (符合要求)
- `batch_size`: 10 ✓ (符合要求)
- `batch_timeout`: "5s" ✓ (符合要求)
- `enable_retry`: true ✓ (符合要求)
- `jwt_token`: "" ✗ (不符合要求，应为 "your-jwt-token")
- `debug`: false ✓ (符合要求)

## Summary
Gateway Service 的 tracing 配置有两处不符合要求：
1. service_name 格式不正确，应该使用下划线格式 "gateway_service" 而不是连字符格式 "gateway-service"
2. jwt_token 为空字符串，应该设置为 "your-jwt-token"