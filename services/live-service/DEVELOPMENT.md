# 直播服务开发指南

## 目录

1. [项目概述](#项目概述)
2. [技术栈](#技术栈)
3. [环境准备](#环境准备)
4. [项目结构](#项目结构)
5. [开发流程](#开发流程)
6. [API接口](#api接口)
7. [推流功能](#推流功能)
8. [测试指南](#测试指南)
9. [部署指南](#部署指南)
10. [故障排除](#故障排除)

## 项目概述

直播服务是基于Go语言开发的实时流媒体平台，支持RTMP推流和HLS播放，提供完整的直播功能包括直播间管理、推流认证、实时互动等。

## 技术栈

- **后端语言**: Go 1.19+
- **Web框架**: Gin
- **ORM框架**: GORM
- **数据库**: MySQL
- **缓存**: Redis
- **认证**: JWT
- **日志**: Zap
- **流媒体服务器**: SRS (Simple Realtime Server)
- **容器化**: Docker

## 环境准备

### 1. 开发环境依赖

```bash
# 安装Go (推荐1.19+)
# 安装Docker和Docker Compose
# 安装MySQL 8.0+
# 安装Redis 6.0+
```

### 2. 项目依赖安装

```bash
# 克隆项目
git clone [项目地址]

# 进入项目目录
cd services/live-service

# 下载Go依赖
go mod tidy
```

### 3. 配置文件设置

复制配置文件模板并修改：
```bash
cp configs/config.yaml.example configs/config.yaml
# 根据实际环境修改配置文件
```

## 项目结构

```
live-service/
├── cmd/                    # 程序入口
│   └── http/              # HTTP服务入口
├── configs/               # 配置文件
├── data/                  # 数据文件
├── docs/                  # 文档
├── internal/              # 内部代码
│   ├── config/           # 配置解析
│   ├── di/               # 依赖注入
│   ├── dto/              # 数据传输对象
│   ├── handler/          # 请求处理器
│   ├── middleware/       # 中间件
│   ├── model/            # 数据模型
│   ├── repository/       # 数据访问层
│   ├── service/          # 业务逻辑层
│   └── util/             # 工具类
├── pkg/                  # 公共包
├── scripts/              # 脚本文件
└── go.mod               # Go模块定义
```

## 开发流程

### 1. 启动开发环境

```bash
# 启动数据库和缓存服务
docker-compose up -d mysql redis

# 启动SRS流媒体服务器
./scripts/start-srs.sh

# 启动直播服务
go run cmd/http/main.go
```

### 2. 数据库迁移

```bash
# 运行数据库迁移
go run cmd/migrate/main.go
```

### 3. 代码开发

遵循以下开发规范：
- 使用Gin框架处理HTTP请求
- 使用GORM进行数据库操作
- 使用JWT进行身份验证
- 使用Zap记录日志
- 编写单元测试

## API接口

### 基础接口

1. **健康检查**
   ```
   GET /health
   ```

2. **直播间管理**
   ```
   POST   /api/v1/live/rooms        # 创建直播间
   GET    /api/v1/live/rooms        # 获取直播间列表
   GET    /api/v1/live/rooms/:id    # 获取直播间详情
   PUT    /api/v1/live/rooms/:id    # 更新直播间
   DELETE /api/v1/live/rooms/:id    # 删除直播间
   GET    /api/v1/live/rooms/my     # 获取我的直播间
   ```

3. **推流管理**
   ```
   GET    /api/v1/live/publish/:roomId/info     # 获取推流信息
   POST   /api/v1/live/publish/:roomId/url      # 生成推流地址
   POST   /api/v1/live/publish/:roomId/start    # 开始推流
   POST   /api/v1/live/publish/:roomId/stop     # 停止推流
   ```

4. **观看管理**
   ```
   POST   /api/v1/live/rooms/:roomId/viewers/join      # 加入观看
   POST   /api/v1/live/rooms/:roomId/viewers/leave     # 离开观看
   GET    /api/v1/live/rooms/:roomId/viewers/count     # 获取观看人数
   ```

5. **聊天互动**
   ```
   POST   /api/v1/live/rooms/:roomId/chats/message     # 发送消息
   POST   /api/v1/live/rooms/:roomId/chats/gift        # 发送礼物
   GET    /api/v1/live/rooms/:roomId/chats             # 获取聊天记录
   ```

## 推流功能

### 推流架构

直播服务使用SRS作为流媒体服务器，支持RTMP推流和HLS播放。

### 推流流程

1. 用户创建直播间
2. 系统生成推流地址和密钥
3. 用户使用OBS/FFmpeg等工具推流
4. SRS接收并处理视频流
5. 系统生成HLS片段供播放

### 推流地址格式

- **推流地址**: `rtmp://localhost:1935/live/{stream_key}`
- **播放地址**: `http://localhost:7080/live/{stream_key}.m3u8`

## 测试指南

### 单元测试

运行所有单元测试：
```bash
go test ./...
```

运行特定包的测试：
```bash
go test ./internal/service/...
```

### 推流测试

参考 [推流测试报告](docs/streaming-test-report.md) 进行完整的推流功能测试。

### API测试

使用curl或Postman测试API接口：

```bash
# 健康检查
curl http://localhost:8098/health

# 创建直播间（需要JWT Token）
curl -X POST http://localhost:8098/api/v1/live/rooms \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "测试直播间", "description": "测试描述"}'
```

## 部署指南

### Docker部署

构建Docker镜像：
```bash
docker build -t live-service .
```

运行容器：
```bash
docker run -d \
  --name live-service \
  -p 8098:8098 \
  -v $(pwd)/configs:/app/configs \
  live-service
```

### Docker Compose部署

```bash
docker-compose up -d
```

### Kubernetes部署

使用提供的Kubernetes配置文件部署：
```bash
kubectl apply -f k8s/
```

## 故障排除

### 常见问题

1. **服务无法启动**
   - 检查端口是否被占用
   - 检查配置文件是否正确
   - 检查数据库连接

2. **推流失败**
   - 检查SRS服务器是否运行
   - 验证推流地址和密钥
   - 查看SRS日志获取错误信息

3. **播放失败**
   - 检查HLS文件是否生成
   - 验证播放地址可访问性
   - 检查CORS配置

### 日志查看

```bash
# 查看直播服务日志
tail -f logs/live-service.log

# 查看SRS服务器日志
docker logs -f srs-server
```

### 性能监控

```bash
# 查看系统资源使用情况
top
htop

# 查看网络连接
netstat -tuln | grep :8098
```