# Notice Service Tracing Configuration Check

## Configuration File Location
`/System/Volumes/Data/webcode/service-edt-plat/services/notice-service/configs/config.yaml`

## Current Tracing Configuration
```yaml
tracing:
  enabled: true
  service_name: "notice_service"
  trace_service: "http://localhost:8097"
  sampling_rate: 1.0
  batch_size: 10
  batch_timeout: "5s"
  enable_retry: true
  jwt_token: "your-jwt-token"
  debug: false
```

## Configuration Analysis
- `enabled`: true ✓ (符合要求)
- `service_name`: "notice_service" ✓ (符合要求)
- `trace_service`: "http://localhost:8097" ✓ (符合要求)
- `sampling_rate`: 1.0 ✓ (符合要求)
- `batch_size`: 10 ✓ (符合要求)
- `batch_timeout`: "5s" ✓ (符合要求)
- `enable_retry`: true ✓ (符合要求)
- `jwt_token`: "your-jwt-token" ✓ (符合要求)
- `debug`: false ✓ (符合要求)

## Summary
Notice Service 的 tracing 配置所有项均符合要求。