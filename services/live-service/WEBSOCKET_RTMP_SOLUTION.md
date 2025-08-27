# WebSocket到RTMP转发功能问题解决文档

## 问题描述

1. 使用命令可以直接在SRS Docker服务中看到上传的文件，但通过WebSocket接口上传的视频流在Docker服务中看不到
2. 需要将WebSocketHandler的日志全部写到本地的日志文件中

## 问题分析与解决方案

### 问题1：WebSocket推流数据在Docker中不可见

#### 原因分析
1. SRS配置文件中的录制路径设置正确，但Docker容器内的目录可能未正确创建
2. WebSocketHandler中的RTMP推流功能可能存在配置或实现问题
3. Docker容器的目录映射可能不完整

#### 解决方案
1. **修正SRS启动脚本**：
   - 修复了Docker容器启动命令中的参数错误
   - 确保正确的可执行文件路径`/usr/local/srs/objs/srs`
   - 修正了挂载参数，确保日志目录正确映射

2. **创建目录确保脚本**：
   - 创建了`ensure-srs-dirs.sh`脚本，确保本地和容器内的录制目录都存在
   - 脚本会创建以下目录：
     - 本地：`~/service-edt-plat/services/live-service/data/srs/html/record`
     - 容器内：`/usr/local/srs/objs/nginx/html/record`

3. **验证目录映射**：
   - Docker启动脚本中的目录映射：
     ```bash
     -v ~/service-edt-plat/services/live-service/data/srs/html:/usr/local/srs/objs/nginx/html
     ```
   - 这确保了容器内的录制文件可以在本地访问

### 问题2：WebSocketHandler日志写入本地文件

#### 解决方案
1. **添加日志轮转依赖**：
   - 在`go.mod`中添加了`gopkg.in/natefinch/lumberjack.v2 v2.2.1`依赖
   - 运行`go mod tidy`下载新依赖

2. **增强WebSocketHandler**：
   - 添加了文件日志记录器`fileLogger`字段
   - 创建了`createFileLogger()`函数，用于创建带轮转功能的文件日志记录器
   - 日志文件路径：`/var/log/live-service/websocket.log`（如果无法创建则使用`./logs/websocket.log`）
   - 日志轮转配置：
     - 最大文件大小：100MB
     - 最大保存天数：30天
     - 最大备份数量：10个
     - 启用压缩

3. **改进日志记录**：
   - 在关键函数中同时记录到控制台日志和文件日志
   - 记录的信息包括：
     - WebSocket二进制数据接收
     - RTMP连接创建和错误
     - 数据转发状态
     - FFmpeg进程状态

## 实施的文件修改

### 1. SRS启动脚本修正
文件：`/System/Volumes/Data/webcode/service-edt-plat/services/live-service/scripts/start-srs-custom.sh`
- 修正了Docker容器启动命令
- 确保正确的可执行文件路径

### 2. WebSocketHandler增强
文件：`/System/Volumes/Data/webcode/service-edt-plat/services/live-service/internal/handler/websocket_handler.go`
- 添加了文件日志记录器支持
- 改进了RTMP连接管理和错误处理
- 增强了日志记录功能

### 3. 依赖管理
文件：`/System/Volumes/Data/webcode/service-edt-plat/services/live-service/go.mod`
- 添加了日志轮转库依赖

### 4. 辅助脚本
- `ensure-srs-dirs.sh`：确保SRS录制目录存在
- `test-websocket-rtmp.js`：测试WebSocket到RTMP转发功能

## 验证步骤

### 1. 目录结构验证
```bash
# 运行目录确保脚本
/System/Volumes/Data/webcode/service-edt-plat/services/live-service/scripts/ensure-srs-dirs.sh

# 检查本地目录
ls -la ~/service-edt-plat/services/live-service/data/srs/html/record

# 检查容器内目录
docker exec srs-server ls -la /usr/local/srs/objs/nginx/html/record
```

### 2. 日志功能验证
```bash
# 检查日志文件是否存在
ls -la /var/log/live-service/websocket.log

# 或者检查本地目录
ls -la ./logs/websocket.log
```

### 3. WebSocket到RTMP转发测试
```bash
# 安装Node.js依赖
npm install ws

# 运行测试脚本
node /System/Volumes/Data/webcode/service-edt-plat/services/live-service/test-websocket-rtmp.js
```

## 预期结果

1. **目录映射正常**：
   - SRS容器内的录制文件可以在本地`~/service-edt-plat/services/live-service/data/srs/html/record`目录中看到
   - 目录结构正确，权限设置合理

2. **日志记录正常**：
   - 控制台日志正常输出
   - 文件日志正确写入到`/var/log/live-service/websocket.log`或`./logs/websocket.log`
   - 日志轮转功能正常工作

3. **WebSocket到RTMP转发正常**：
   - WebSocket连接可以正常建立
   - 二进制数据可以正确转发到RTMP服务器
   - SRS服务器可以接收并处理推流数据
   - 录制文件可以正确生成并保存

## 注意事项

1. **权限问题**：
   - 确保应用程序有权限创建`/var/log/live-service`目录
   - 如果没有权限，日志会自动保存到`./logs`目录

2. **Docker容器状态**：
   - 确保SRS容器正在运行
   - 定期运行`ensure-srs-dirs.sh`脚本确保目录存在

3. **日志文件管理**：
   - 日志文件会自动轮转，避免占用过多磁盘空间
   - 可以根据需要调整日志轮转配置

4. **FFmpeg依赖**：
   - 确保服务器上安装了FFmpeg
   - FFmpeg用于将WebSocket数据转发到RTMP服务器