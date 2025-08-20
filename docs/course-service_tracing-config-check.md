# Course Service Tracing Configuration Check

## Configuration File Location
`/System/Volumes/Data/webcode/service-edt-plat/services/course-service/configs/config.yaml`

## Current Tracing Configuration
```yaml
tracing:
  enabled: true
  service_name: "course-service"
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
- `service_name`: "course-service" ✗ (不符合要求，应为 "course_service")
- `trace_service`: "http://localhost:8097" ✓ (符合要求)
- `sampling_rate`: 1.0 ✓ (符合要求)
- `batch_size`: 10 ✓ (符合要求)
- `batch_timeout`: "5s" ✓ (符合要求)
- `enable_retry`: true ✓ (符合要求)
- `jwt_token`: "your-jwt-token" ✓ (符合要求)
- `debug`: false ✓ (符合要求)

## Summary
Course Service 的 tracing 配置大部分符合要求，但 service_name 格式不正确，应该使用下划线格式 "course_service" 而不是连字符格式 "course-service"。