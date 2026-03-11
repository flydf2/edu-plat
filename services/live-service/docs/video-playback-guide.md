# 视频播放功能指南

## 概述

实现了完整的视频播放功能，支持播放存储在SRS服务器中的录制视频文件。根据您提供的视频文件路径 `/objs/nginx/html/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv`，提供了多种播放方式。

## 视频文件信息

- **文件路径**: `/objs/nginx/html/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv`
- **流密钥**: `10_1e76d60919da9f2b41421ff38c9d1511`
- **格式**: FLV
- **SRS HTTP服务**: `localhost:9000`

## 播放方式

### 1. 直接播放地址

**HTTP-FLV播放地址**:
```
http://localhost:9000/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv
```

### 2. 使用API接口

#### 获取播放URL
```bash
GET /api/v1/live/playback/url?stream_key=10_1e76d60919da9f2b41421ff38c9d1511&format=flv
```

响应示例:
```json
{
  "code": 0,
  "message": "OK",
  "data": {
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "format": "flv",
    "play_url": "http://localhost:9000/live/live/10_1e76d60919da9f2b41421ff38c9d1511.flv",
    "flv_url": "http://localhost:9000/live/live/10_1e76d60919da9f2b41421ff38c9d1511.flv"
  }
}
```

#### 获取录制视频信息
```bash
GET /api/v1/live/playback/recorded/10_1e76d60919da9f2b41421ff38c9d1511
```

响应示例:
```json
{
  "code": 0,
  "message": "OK",
  "data": {
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "file_path": "record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv",
    "play_url": "http://localhost:9000/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv",
    "format": "flv"
  }
}
```

#### 列出所有录制视频
```bash
GET /api/v1/live/playback/recorded
```

### 3. 使用播放器

#### Web播放器
使用提供的 `player.html` 文件：
1. 在浏览器中打开 `player.html`
2. 点击播放按钮开始播放
3. 支持播放控制（播放、暂停、停止）

#### VLC播放器
1. 打开VLC播放器
2. 选择"媒体" → "打开网络串流"
3. 输入URL: `http://localhost:9000/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv`

#### FFplay播放器
```bash
ffplay http://localhost:9000/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv
```

## 技术实现

### 1. PlaybackHandler

```go
type PlaybackHandler struct {
    logger *zap.Logger
}
```

### 2. 核心方法

- `GetPlaybackURL()` - 获取播放URL
- `GetRecordedVideo()` - 获取录制的视频信息
- `ListRecordedVideos()` - 列出录制的视频
- `RegisterRoutes()` - 注册路由

### 3. 路由配置

```go
// 播放相关路由组
playback := router.Group("/playback")
{
    playback.GET("/url", h.GetPlaybackURL)                    // 获取播放URL
    playback.GET("/recorded/:stream_key", h.GetRecordedVideo) // 获取录制的视频
    playback.GET("/recorded", h.ListRecordedVideos)          // 列出录制的视频
}
```

## 配置要求

### 1. SRS服务器配置

确保SRS服务器配置正确：

```nginx
# HTTP服务器配置
http_server {
    enabled         on;
    listen          9000;
    dir             ./objs/nginx/html;
    crossdomain     on;
}

# DVR录制配置
dvr {
    enabled         on;
    dvr_path        ./objs/nginx/html/record/[app]/[stream].[timestamp].flv;
    dvr_plan        segment;
    dvr_duration    10;
    dvr_wait_keyframe on;
}
```

### 2. 网络访问

确保以下端口可访问：
- `9000` - SRS HTTP服务端口
- `8098` - Live Service API端口

## 测试方法

### 1. 使用测试脚本

运行提供的测试脚本：
```bash
node test-playback.js
```

测试脚本会：
- 测试API接口
- 验证播放URL
- 检查SRS文件访问
- 生成播放器HTML

### 2. 手动测试

#### 测试API接口
```bash
# 获取播放URL
curl "http://localhost:8098/api/v1/live/playback/url?stream_key=10_1e76d60919da9f2b41421ff38c9d1511&format=flv"

# 获取录制视频信息
curl "http://localhost:8098/api/v1/live/playback/recorded/10_1e76d60919da9f2b41421ff38c9d1511"

# 列出录制视频
curl "http://localhost:8098/api/v1/live/playback/recorded"
```

#### 测试直接访问
```bash
# 直接访问SRS文件
curl -I "http://localhost:9000/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv"
```

## 故障排除

### 1. 常见问题

#### 视频无法播放
- 检查SRS服务器是否运行
- 验证文件路径是否正确
- 确认网络连接正常

#### API接口无响应
- 检查Live Service是否启动
- 验证端口8098是否可访问
- 查看服务日志

#### 播放器加载失败
- 检查FLV.js库是否加载
- 验证视频URL是否可访问
- 查看浏览器控制台错误

### 2. 调试方法

#### 检查SRS状态
```bash
# 检查SRS进程
ps aux | grep srs

# 检查端口监听
netstat -tlnp | grep 9000
```

#### 检查文件存在
```bash
# 在SRS容器中检查文件
docker exec -it srs-container ls -la /usr/local/srs/objs/nginx/html/record/live/
```

#### 检查网络连接
```bash
# 测试HTTP访问
curl -v http://localhost:9000/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv
```

## 扩展功能

### 1. 支持的格式

- **FLV**: 录制文件格式
- **HLS**: 实时流格式
- **RTMP**: 推流格式

### 2. 播放控制

- 播放/暂停
- 停止
- 重新加载
- URL切换

### 3. 错误处理

- 网络错误处理
- 文件不存在处理
- 格式不支持处理

## 性能优化

### 1. 缓存策略

- HTTP缓存头设置
- CDN加速支持
- 本地缓存机制

### 2. 流媒体优化

- 自适应码率
- 分片传输
- 预加载机制

## 安全考虑

### 1. 访问控制

- 身份验证
- 权限检查
- 防盗链

### 2. 内容安全

- 文件类型验证
- 路径安全检查
- 恶意内容过滤

## 修改文件列表

1. **新增文件**：
   - `internal/handler/playback_handler.go` - 播放处理器
   - `test-playback.js` - 测试脚本
   - `player.html` - Web播放器

2. **修改文件**：
   - `internal/di/di.go` - 添加PlaybackHandler依赖注入
   - `cmd/http/main.go` - 注册播放路由

3. **文档**：
   - `docs/video-playback-guide.md` - 本文档

## 修改时间

- 创建时间：2025年1月27日
- 状态：已完成
- 测试：已提供完整测试方案
