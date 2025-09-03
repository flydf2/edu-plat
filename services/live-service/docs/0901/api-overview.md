# Live Service API 接口总览

## 项目概述
Live Service是一个基于Go语言开发的直播服务微服务，提供完整的直播功能，包括直播间管理、推流管理、观看管理、聊天管理等核心功能。

## 技术架构
- **后端语言**: Go (Golang)
- **Web框架**: Gin
- **数据库**: MySQL
- **缓存**: Redis
- **流媒体**: SRS (Simple Realtime Server)
- **实时通信**: WebSocket
- **认证**: JWT

## API分类总览

### 1. HTTP REST API
- **版本**: v1, v2
- **基础路径**: `/api/v1/live`, `/api/v2/live`
- **协议**: HTTP/HTTPS
- **认证**: JWT Bearer Token

#### 1.1 健康检查接口
- `GET /health` - 服务健康检查
- `GET /api/v1/live/health` - 直播服务健康检查

#### 1.2 直播间管理接口
- `POST /api/v1/live/rooms` - 创建直播间
- `GET /api/v1/live/rooms` - 获取直播间列表
- `GET /api/v1/live/rooms/all` - 获取所有房间列表
- `GET /api/v1/live/rooms/:roomId` - 获取直播间详情
- `PUT /api/v1/live/rooms/:roomId` - 更新直播间
- `DELETE /api/v1/live/rooms/:roomId` - 删除直播间
- `POST /api/v1/live/rooms/:roomId/start` - 开始直播
- `POST /api/v1/live/rooms/:roomId/stop` - 停止直播
- `POST /api/v1/live/rooms/:roomId/pause` - 暂停直播
- `GET /api/v1/live/rooms/my` - 获取我的直播间
- `POST /api/v1/live/rooms/:roomId/like` - 点赞直播间
- `POST /api/v1/live/rooms/:roomId/share` - 分享直播间
- `GET /api/v1/live/rooms/:roomId/stats` - 获取直播间统计

#### 1.3 观看管理接口
- `GET /api/v1/live/rooms/:roomId/viewers` - 获取观众列表
- `GET /api/v1/live/rooms/:roomId/viewers/count` - 获取观看人数
- `POST /api/v1/live/rooms/:roomId/viewers/join` - 加入直播间
- `POST /api/v1/live/rooms/:roomId/viewers/leave` - 离开直播间
- `POST /api/v1/live/rooms/:roomId/viewers/heartbeat` - 心跳保活

#### 1.4 聊天管理接口
- `GET /api/v1/live/rooms/:roomId/chats` - 获取聊天记录
- `GET /api/v1/live/rooms/:roomId/chats/recent` - 获取最近消息
- `POST /api/v1/live/rooms/:roomId/chats/message` - 发送消息
- `POST /api/v1/live/rooms/:roomId/chats/gift` - 发送礼物
- `DELETE /api/v1/live/rooms/:roomId/chats/:messageId` - 删除消息
- `POST /api/v1/live/rooms/:roomId/chats/system/message` - 发送系统消息

#### 1.5 推流管理接口
- `GET /api/v1/live/publish/:roomId/info` - 获取推流信息
- `POST /api/v1/live/publish/:roomId/url` - 生成推流地址
- `POST /api/v1/live/publish/:roomId/prepare` - 准备推流
- `POST /api/v1/live/publish/:roomId/start` - 开始推流
- `POST /api/v1/live/publish/:roomId/stop` - 停止推流
- `POST /api/v1/live/publish/:roomId/pause` - 暂停推流
- `POST /api/v1/live/publish/:roomId/resume` - 恢复推流
- `PUT /api/v1/live/publish/:roomId/quality` - 更新推流质量
- `POST /api/v1/live/publish/:roomId/device/test` - 测试设备
- `GET /api/v1/live/publish/:roomId/device/status` - 获取设备状态

#### 1.6 SRS认证回调接口
- `POST /api/v1/live/auth/publish` - 推流认证回调
- `POST /api/v1/live/auth/play` - 播放认证回调

### 2. WebSocket API
- **版本**: v1, v2
- **协议**: WebSocket
- **消息格式**: JSON
- **实时性**: 支持实时双向通信

#### 2.1 WebSocket v1 接口
- `GET /api/v1/live/ws/publish/:streamKey` - 推流WebSocket端点
- `GET /api/v1/live/ws/watch/:roomId` - 观看WebSocket端点

#### 2.2 WebSocket v2 接口
- `GET /api/v2/live/ws` - 统一WebSocket端点

## Channel 推流方式详解

### 1. RTMP推流
- **Provider**: `RTMPProvider`
- **特点**: 传统推流方式，兼容性好
- **用途**: 标准RTMP推流到SRS服务器
- **配置**: 服务器URL、应用名、流密钥

### 2. WebRTC推流
- **Provider**: `WebRTCProvider`
- **特点**: 现代Web标准，低延迟
- **用途**: 浏览器端推流，支持数据通道
- **配置**: 数据通道ID、WebRTC端口等

### 3. FFmpeg推流
- **Provider**: `FFmpegProvider`
- **特点**: 功能强大，支持多种格式
- **用途**: 专业推流工具集成
- **配置**: 编码格式、码率、分辨率、帧率等

### 4. FFmpeg-Goav推流
- **Provider**: `FFmpegGoavProvider`
- **特点**: Go语言原生，性能优化
- **用途**: 无需外部FFmpeg依赖
- **配置**: 与FFmpeg配置兼容

### 5. Redis Stream推流
- **Provider**: `RedisStreamProvider`
- **特点**: 基于Redis Stream，支持持久化
- **用途**: 分布式推流，数据存储
- **配置**: 流密钥、最大长度等

## 数据模型

### 1. 直播间模型 (LiveRoom)
- 基本信息：ID、标题、描述、分类、标签
- 状态管理：创建、直播中、暂停、结束
- 统计信息：观看人数、点赞数、分享数

### 2. 观看者模型 (LiveViewer)
- 用户信息：用户ID、用户名、头像
- 观看状态：在线、离线、心跳时间
- 平台信息：Web、移动端、APP

### 3. 聊天消息模型 (LiveChat)
- 消息内容：文本、礼物、系统消息
- 发送者信息：用户ID、用户名、头像
- 时间信息：发送时间、删除时间

### 4. 流记录模型 (StreamRecord)
- 流信息：流密钥、房间ID、推流地址
- 状态管理：准备、推流中、暂停、结束
- 质量信息：编码格式、码率、分辨率

## 认证与权限

### 1. JWT认证
- **算法**: HS256
- **有效期**: 可配置
- **刷新机制**: 支持Token刷新

### 2. 权限控制
- **公开接口**: 健康检查、直播间列表、观看统计等
- **用户接口**: 创建房间、发送消息、加入观看等
- **房主接口**: 房间管理、推流控制等
- **管理员接口**: 系统消息、内容管理等

## 性能特性

### 1. 高并发支持
- **连接池管理**: 复用WebSocket连接
- **异步处理**: 非阻塞I/O操作
- **负载均衡**: 支持多实例部署

### 2. 实时性保证
- **低延迟**: WebRTC支持毫秒级延迟
- **高吞吐**: 支持高码率视频流
- **稳定性**: 自动重连和错误恢复

### 3. 扩展性设计
- **微服务架构**: 模块化设计，易于扩展
- **配置化**: 支持动态配置调整
- **插件化**: Provider接口支持自定义实现

## 部署与运维

### 1. 环境要求
- **Go版本**: 1.19+
- **数据库**: MySQL 8.0+
- **缓存**: Redis 6.0+
- **流媒体**: SRS 4.0+

### 2. 配置管理
- **配置文件**: `configs/config.yaml`
- **环境变量**: 支持环境变量覆盖
- **动态配置**: 支持运行时配置更新

### 3. 监控与日志
- **健康检查**: 内置健康检查接口
- **日志系统**: 结构化日志，支持多种级别
- **指标监控**: 连接数、推流状态等关键指标

## 开发指南

### 1. 本地开发
```bash
# 克隆项目
git clone <repository-url>

# 安装依赖
go mod download

# 运行服务
go run cmd/http/main.go
```

### 2. 测试
```bash
# 运行单元测试
go test ./...

# 运行集成测试
go test -tags=integration ./...
```

### 3. 构建部署
```bash
# 构建二进制文件
go build -o bin/live-service cmd/http/main.go

# 运行服务
./bin/live-service
```

## 相关文档
- [HTTP API 接口文档](./http-api-reference.md)
- [WebSocket API 接口文档](./websocket-api-reference.md)
- [开发指南](../DEVELOPMENT.md)
- [部署指南](../deployment-guide.md)

## 更新记录
- **2024-09-01**: 创建API接口总览文档
- **版本**: 1.0.0
- **维护者**: Live Service 开发团队
