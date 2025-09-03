# Live Service API 接口文档

## 文档概述
本文档集合包含了Live Service微服务的完整API接口说明，涵盖了HTTP REST API和WebSocket API的所有功能。

## 文档结构

### 1. [API接口总览](./api-overview.md)
- 项目概述和技术架构
- API分类总览
- Channel推流方式详解
- 数据模型说明
- 认证与权限
- 性能特性
- 部署与运维指南

### 2. [HTTP API接口文档](./http-api-reference.md)
- 基础信息和认证方式
- 健康检查接口
- 直播间管理接口
- 观看管理接口
- 聊天管理接口
- 推流管理接口
- SRS认证回调接口
- 错误码说明和注意事项

### 3. [WebSocket API接口文档](./websocket-api-reference.md)
- WebSocket v1和v2接口说明
- 消息格式和类型
- 各种推流方式详解
- Channel使用详解
- 连接管理和错误处理
- 性能优化建议
- 使用示例

## 快速开始

### 1. 查看接口总览
如果您想了解整个API的结构和功能，请先阅读 [API接口总览](./api-overview.md)。

### 2. 开发HTTP接口
如果您需要开发HTTP REST API相关的功能，请参考 [HTTP API接口文档](./http-api-reference.md)。

### 3. 开发WebSocket功能
如果您需要开发实时通信功能，请参考 [WebSocket API接口文档](./websocket-api-reference.md)。

## 主要特性

### HTTP API特性
- **RESTful设计**: 遵循REST架构原则
- **JWT认证**: 安全的用户认证机制
- **分层权限**: 公开、用户、房主、管理员四级权限
- **标准响应**: 统一的响应格式和错误处理

### WebSocket API特性
- **实时通信**: 支持实时双向通信
- **多种推流**: RTMP、WebRTC、FFmpeg、FFmpeg-Goav
- **Channel架构**: 模块化的推流提供者设计
- **连接管理**: 完善的连接状态管理和错误恢复

### Channel推流特性
- **RTMP**: 传统推流，兼容性好
- **WebRTC**: 现代Web标准，低延迟
- **FFmpeg**: 功能强大，支持多种格式
- **FFmpeg-Goav**: Go语言原生，性能优化
- **Redis Stream**: 分布式推流，支持持久化

## 技术栈

- **后端**: Go (Golang)
- **Web框架**: Gin
- **数据库**: MySQL
- **缓存**: Redis
- **流媒体**: SRS
- **实时通信**: WebSocket
- **认证**: JWT

## 开发环境

### 系统要求
- Go 1.19+
- MySQL 8.0+
- Redis 6.0+
- SRS 4.0+

### 本地开发
```bash
# 克隆项目
git clone <repository-url>

# 进入项目目录
cd live-service

# 安装依赖
go mod download

# 运行服务
go run cmd/http/main.go
```

## 测试

### 单元测试
```bash
go test ./...
```

### 集成测试
```bash
go test -tags=integration ./...
```

## 部署

### 构建
```bash
go build -o bin/live-service cmd/http/main.go
```

### 运行
```bash
./bin/live-service
```

## 配置

配置文件位于 `configs/config.yaml`，支持以下配置项：

- **服务器配置**: 端口、模式、超时等
- **数据库配置**: MySQL连接参数
- **Redis配置**: Redis连接参数
- **JWT配置**: 密钥、过期时间等
- **SRS配置**: 流媒体服务器参数
- **日志配置**: 日志级别、输出等

## 监控与日志

- **健康检查**: `/health` 端点
- **结构化日志**: 支持多种日志级别
- **性能指标**: 连接数、推流状态等

## 安全考虑

- **JWT认证**: 所有敏感操作都需要有效Token
- **权限控制**: 基于角色的访问控制
- **输入验证**: 严格的参数验证和过滤
- **HTTPS支持**: 生产环境建议使用HTTPS

## 性能优化

- **连接池**: WebSocket连接复用
- **异步处理**: 非阻塞I/O操作
- **缓存策略**: Redis缓存热点数据
- **负载均衡**: 支持多实例部署

## 故障排除

### 常见问题
1. **连接失败**: 检查网络和防火墙设置
2. **认证错误**: 验证JWT Token的有效性
3. **推流失败**: 检查SRS服务器状态和配置
4. **性能问题**: 监控资源使用情况和连接数

### 调试方法
- 查看服务日志
- 使用健康检查接口
- 监控连接状态
- 检查数据库连接

## 更新日志

### v1.0.0 (2024-09-01)
- 创建完整的API接口文档
- 支持HTTP REST API和WebSocket API
- 实现多种推流方式
- 完善的身份认证和权限控制

## 贡献指南

如果您发现文档中的错误或有改进建议，请：

1. 创建Issue描述问题
2. 提交Pull Request修复问题
3. 遵循项目的代码规范
4. 添加必要的测试用例

## 联系方式

- **项目地址**: [GitHub Repository]
- **问题反馈**: [GitHub Issues]
- **开发团队**: Live Service 开发团队

## 许可证

本项目采用 [许可证类型] 许可证，详情请查看LICENSE文件。

---

*最后更新时间: 2024-09-01*
*文档版本: 1.0.0*
