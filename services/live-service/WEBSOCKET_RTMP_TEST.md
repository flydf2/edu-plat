# WebSocket推流到RTMP功能测试指南

## 概述

本文档介绍了如何测试WebSocket推流到RTMP的功能。该功能允许客户端通过WebSocket连接将音视频数据推送到服务器，服务器再将数据转发到RTMP服务器进行直播。

## 系统架构

```
[客户端] --(WebSocket)--> [直播服务] --(RTMP)--> [SRS服务器] --(HLS/RTMP)--> [观众]
```

## 已完成的工作

1. **SRS服务器配置修正**：
   - 修正了SRS配置文件中的语法错误
   - 将[publish](file:///System/Volumes/Data/webcode/service-edt-plat/services/live-service/configs/srs.conf#L171-L176)、[play](file:///System/Volumes/Data/webcode/service-edt-plat/services/live-service/configs/srs.conf#L178-L181)和[http_hooks](file:///System/Volumes/Data/webcode/service-edt-plat/services/live-service/configs/srs.conf#L184-L201)块正确放置在[vhost __defaultVhost__](file:///System/Volumes/Data/webcode/service-edt-plat/services/live-service/configs/srs.conf#L29-L169)块内部
   - 成功启动了SRS流媒体服务器

2. **WebSocket处理器增强**：
   - 添加了RTMP连接管理功能
   - 实现了使用FFmpeg将WebSocket二进制数据转发到RTMP服务器
   - 添加了错误处理和重试机制
   - 使用配置文件中的RTMP服务器URL

3. **配置文件更新**：
   - 更新了配置结构体以匹配配置文件中的RTMP服务器URL配置

## 测试环境准备

### 1. 启动SRS服务器

```bash
# 使用简化脚本启动SRS服务器
/System/Volumes/Data/webcode/service-edt-plat/services/live-service/scripts/start-srs-simple.sh
```

### 2. 启动直播服务

确保直播服务已经在端口8098上运行。

### 3. 生成测试Token

运行以下命令生成测试JWT token：

```bash
cd /System/Volumes/Data/webcode/service-edt-plat/services/live-service
go run generate-test-token.go
```

### 4. 获取测试房间信息

运行测试脚本获取测试房间信息：

```bash
/System/Volumes/Data/webcode/service-edt-plat/services/live-service/test-rtmp.sh
```

## 测试步骤

### 1. WebSocket推流测试

使用Node.js脚本进行WebSocket推流测试：

```bash
# 安装WebSocket客户端库
npm install ws

# 运行测试脚本
node /System/Volumes/Data/webcode/service-edt-plat/services/live-service/test-websocket-push.js
```

### 2. RTMP播放测试

使用播放器播放RTMP流：

```bash
# 使用ffplay播放RTMP流
ffplay rtmp://localhost:1935/live/STREAM_KEY

# 使用VLC播放RTMP流
vlc rtmp://localhost:1935/live/STREAM_KEY
```

### 3. HLS播放测试

使用浏览器或播放器播放HLS流：

```
http://localhost:7080/live/STREAM_KEY.m3u8
```

## 验证结果

### 成功标志

1. WebSocket连接成功建立
2. WebSocket能够发送音视频数据
3. SRS服务器能够接收RTMP推流
4. 观众能够通过RTMP或HLS播放直播流
5. 录制功能正常工作（如果启用）

### 常见问题排查

1. **WebSocket连接失败**：
   - 检查直播服务是否运行
   - 检查网络连接
   - 验证认证token是否有效

2. **RTMP推流失败**：
   - 检查SRS服务器是否运行
   - 检查RTMP服务器URL配置
   - 检查FFmpeg是否正确安装

3. **播放失败**：
   - 检查推流是否成功
   - 检查播放地址是否正确
   - 检查防火墙设置

## 相关文件

- `/System/Volumes/Data/webcode/service-edt-plat/services/live-service/internal/handler/websocket_handler.go` - WebSocket处理器实现
- `/System/Volumes/Data/webcode/service-edt-plat/services/live-service/configs/config.yaml` - 配置文件
- `/System/Volumes/Data/webcode/service-edt-plat/services/live-service/configs/custom_srs.conf` - SRS自定义配置文件
- `/System/Volumes/Data/webcode/service-edt-plat/services/live-service/scripts/start-srs-simple.sh` - SRS启动脚本
- `/System/Volumes/Data/webcode/service-edt-plat/services/live-service/test-rtmp.sh` - 测试脚本
- `/System/Volumes/Data/webcode/service-edt-plat/services/live-service/test-websocket-push.js` - WebSocket推流测试脚本

## 注意事项

1. 确保所有服务都在运行
2. 确保端口没有被占用
3. 确保FFmpeg已正确安装
4. 确保测试视频文件格式正确（FLV格式）
5. 在生产环境中需要加强安全措施