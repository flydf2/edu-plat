# File Service Tracing Configuration Check

## Configuration File Location
`/System/Volumes/Data/webcode/service-edt-plat/services/file-service/configs/config.yaml`

## Current Tracing Configuration
**Tracing configuration section is missing** in the config.yaml file.

## Configuration Analysis
- `tracing` section: Not found ✗ (配置缺失)

## Summary
File Service 的 config.yaml 文件中缺少完整的 tracing 配置部分，需要添加以下配置：
```yaml
tracing:
  enabled: true
  service_name: "file_service"
  trace_service: "http://localhost:8097"
  sampling_rate: 1.0
  batch_size: 10
  batch_timeout: "5s"
  enable_retry: true
  jwt_token: "your-jwt-token"
  debug: false
```