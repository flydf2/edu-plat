# FFmpeg RTMP推流功能使用说明

## 🎯 功能概述

WebSocketV2Handler新增了`rtmp_ffmpeg_push`消息类型，支持通过WebSocket控制FFmpeg进行RTMP推流。该功能允许客户端：

- 启动FFmpeg推流进程
- 配置推流参数（编码、分辨率、码率等）
- 监控推流状态
- 停止推流进程

## 📡 消息类型

### 1. 启动FFmpeg推流

**消息类型**: `rtmp_ffmpeg_push`  
**操作**: `start`

```json
{
    "type": "rtmp_ffmpeg_push",
    "action": "start",
    "stream_key": "test_stream",
    "payload": {
        "input_source": "testsrc",
        "video_codec": "libx264",
        "audio_codec": "aac",
        "resolution": "1280x720",
        "bitrate": "2000k",
        "frame_rate": "30",
        "duration": 0,
        "preset": "ultrafast",
        "tune": "zerolatency"
    },
    "timestamp": 1693200000
}
```

**参数说明**:
- `input_source`: 输入源类型
  - `testsrc`: 测试视频源（默认）
  - `file`: 文件输入源
- `video_codec`: 视频编码器
  - `libx264`: H.264编码（默认）
  - `h264_nvenc`: NVIDIA硬件编码
  - `libx265`: H.265编码
  - `vp8`, `vp9`: VP8/VP9编码
- `audio_codec`: 音频编码器
  - `aac`: AAC编码（默认）
  - `mp3`: MP3编码
  - `opus`: Opus编码
- `resolution`: 视频分辨率（如：1280x720）
- `bitrate`: 视频码率（如：2000k）
- `frame_rate`: 帧率（如：30）
- `duration`: 推流时长（秒），0表示无限推流
- `preset`: 编码预设
  - `ultrafast`: 最快编码（默认）
  - `superfast`, `veryfast`, `faster`, `fast`, `medium`, `slow`, `slower`, `veryslow`, `placebo`
- `tune`: 编码调优
  - `zerolatency`: 零延迟（默认）
  - `film`, `animation`, `grain`, `stillimage`, `fastdecode`, `fastencode`

### 2. 停止FFmpeg推流

**消息类型**: `rtmp_ffmpeg_push`  
**操作**: `stop`

```json
{
    "type": "rtmp_ffmpeg_push",
    "action": "stop",
    "stream_key": "test_stream",
    "timestamp": 1693200000
}
```

### 3. 查询推流状态

**消息类型**: `rtmp_ffmpeg_push`  
**操作**: `status`

```json
{
    "type": "rtmp_ffmpeg_push",
    "action": "status",
    "stream_key": "test_stream",
    "timestamp": 1693200000
}
```

## 📥 响应消息

### 1. 推流启动成功

```json
{
    "type": "rtmp_ffmpeg_push_started",
    "stream_key": "test_stream",
    "rtmp_url": "rtmp://localhost:1935/live/test_stream",
    "payload": {
        "rtmp_url": "rtmp://localhost:1935/live/test_stream",
        "config": {
            "input_source": "testsrc",
            "video_codec": "libx264",
            "audio_codec": "aac",
            "resolution": "1280x720",
            "bitrate": "2000k",
            "frame_rate": "30",
            "duration": 0,
            "preset": "ultrafast",
            "tune": "zerolatency"
        }
    },
    "timestamp": 1693200000
}
```

### 2. 推流状态查询结果

```json
{
    "type": "rtmp_ffmpeg_status",
    "stream_key": "test_stream",
    "payload": {
        "status": "running",
        "start_time": "2025-08-28T14:00:00Z"
    },
    "timestamp": 1693200000
}
```

### 3. 错误响应

```json
{
    "type": "error",
    "payload": "FFmpeg推流已在进行中",
    "timestamp": 1693200000
}
```

## 🔧 使用流程

### 1. 建立WebSocket连接

```javascript
const ws = new WebSocket('ws://localhost:8080/ws/publish/test_stream');
```

### 2. 加入房间

```javascript
const joinMessage = {
    type: 'publisher',
    action: 'join',
    room_id: 'test_room',
    stream_key: 'test_stream',
    timestamp: Date.now()
};
ws.send(JSON.stringify(joinMessage));
```

### 3. 启动FFmpeg推流

```javascript
const ffmpegMessage = {
    type: 'rtmp_ffmpeg_push',
    action: 'start',
    stream_key: 'test_stream',
    payload: {
        input_source: 'testsrc',
        video_codec: 'libx264',
        audio_codec: 'aac',
        resolution: '1280x720',
        bitrate: '2000k',
        frame_rate: '30'
    },
    timestamp: Date.now()
};
ws.send(JSON.stringify(ffmpegMessage));
```

### 4. 查询状态

```javascript
const statusMessage = {
    type: 'rtmp_ffmpeg_push',
    action: 'status',
    stream_key: 'test_stream',
    timestamp: Date.now()
};
ws.send(JSON.stringify(statusMessage));
```

### 5. 停止推流

```javascript
const stopMessage = {
    type: 'rtmp_ffmpeg_push',
    action: 'stop',
    stream_key: 'test_stream',
    timestamp: Date.now()
};
ws.send(JSON.stringify(stopMessage));
```

## 📊 状态管理

### 推流状态

- `running`: 推流进行中
- `stopped`: 推流已停止
- `error`: 推流出错

### 进程管理

- 每个streamKey对应一个FFmpeg进程
- 支持多路并发推流
- 自动进程状态跟踪
- 优雅停止和资源清理

## 🚀 测试客户端

项目提供了完整的测试客户端 `test-ffmpeg-rtmp-push.js`：

```bash
# 安装依赖
npm install ws

# 运行测试
node test-ffmpeg-rtmp-push.js
```

测试客户端会：
1. 建立WebSocket连接
2. 加入推流房间
3. 启动FFmpeg推流
4. 查询推流状态
5. 停止推流并关闭连接

## ⚠️ 注意事项

### 1. 前置条件
- 确保SRS服务器运行在 `rtmp://localhost:1935`
- 确保FFmpeg已安装并可用
- 确保WebSocket服务正常运行

### 2. 资源管理
- 每个推流会占用系统资源
- 建议合理控制并发推流数量
- 及时停止不需要的推流

### 3. 错误处理
- 推流启动失败会返回错误消息
- 网络异常会自动清理资源
- 建议实现重试机制

### 4. 性能优化
- 选择合适的编码预设
- 根据网络条件调整码率
- 使用硬件编码加速（如可用）

## 🔮 扩展功能

### 1. 自定义输入源
支持从文件、摄像头、网络流等输入源推流

### 2. 转码功能
支持多种格式间的转码

### 3. 录制功能
支持推流的同时录制到本地文件

### 4. 多路输出
支持同时推流到多个目标服务器

## 🔄 推流方法集成

### 推流优先级

FFmpeg推流已完全集成到现有的推流架构中，在`pushToOSSRS`方法中按以下优先级处理：

1. **RTMP连接** (最高优先级)
   - 使用joy4库建立的RTMP连接
   - 直接推送音视频数据

2. **FFmpeg进程** (中等优先级)
   - 通过FFmpeg进程进行推流
   - 支持状态监控和健康检查
   - 适用于测试源或文件输入

3. **WebRTC连接** (最低优先级)
   - 通过WebRTC数据通道推流
   - 适用于浏览器端推流

### 集成特性

- **自动检测**: 自动检测可用的推流方式
- **状态监控**: 实时监控FFmpeg进程状态
- **健康检查**: 定期检查进程运行时间和配置
- **统计记录**: 记录推流数据统计信息
- **优雅降级**: 按优先级自动选择推流方式

### 使用场景

1. **开发测试**: 使用FFmpeg testsrc生成测试流
2. **文件推流**: 从本地文件或网络源推流
3. **摄像头推流**: 从摄像头设备实时推流
4. **转码推流**: 支持多种格式间的转码推流

---

**版本**: v1.0.0  
**最后更新**: 2025-08-28  
**状态**: 已完成
