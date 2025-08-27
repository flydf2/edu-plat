# 直播推流功能使用指南

## 🎥 推流功能概述

新增的推流功能让主播可以：
- 获取推流地址和密钥
- 管理摄像头、麦克风等设备
- 控制推流状态（开始/停止/暂停）
- 设置推流质量参数
- 监控推流状态

## 🔧 API接口列表

### 1. 推流管理接口

#### 获取推流信息
```http
GET /api/v1/live/publish/{roomId}/info
Authorization: Bearer {token}
```

**响应示例：**
```json
{
  "code": 200,
  "data": {
    "room_id": "live_123456",
    "stream_key": "sk_abcdef123456",
    "push_url": "rtmp://localhost:1935/live/sk_abcdef123456",
    "backup_push_url": "rtmp://backup.localhost:1935/live/sk_abcdef123456",
    "play_urls": {
      "hls": "http://localhost:8098/api/v1/live/live/live_123456/index.m3u8",
      "flv": "http://localhost:7080/flv/sk_abcdef123456.flv"
    },
    "status": "created",
    "settings": {
      "resolution": "1280x720",
      "bitrate": 2000,
      "frame_rate": 30,
      "audio_bitrate": 128,
      "audio_sample": 44100
    },
    "limits": {
      "max_duration": 14400,
      "max_bitrate": 5000,
      "max_viewers": 10000,
      "max_reconnects": 3
    }
  }
}
```

#### 生成推流地址
```http
POST /api/v1/live/publish/{roomId}/url
Authorization: Bearer {token}
```

#### 开始推流
```http
POST /api/v1/live/publish/{roomId}/start
Authorization: Bearer {token}
```

#### 停止推流
```http
POST /api/v1/live/publish/{roomId}/stop
Authorization: Bearer {token}
```

#### 暂停推流
```http
POST /api/v1/live/publish/{roomId}/pause
Authorization: Bearer {token}
```

#### 恢复推流
```http
POST /api/v1/live/publish/{roomId}/resume
Authorization: Bearer {token}
```

### 2. 推流质量设置

#### 更新推流质量
```http
PUT /api/v1/live/publish/{roomId}/quality
Authorization: Bearer {token}
Content-Type: application/json

{
  "resolution": "1920x1080",
  "bitrate": 3000,
  "frame_rate": 60,
  "audio_bitrate": 192
}
```

### 3. 设备管理接口

#### 测试设备
```http
POST /api/v1/live/publish/{roomId}/device/test
Authorization: Bearer {token}
Content-Type: application/json

{
  "device_type": "camera",  // camera, microphone, screen
  "test_type": "detection"  // detection, quality
}
```

#### 获取设备状态
```http
GET /api/v1/live/publish/{roomId}/device/status
Authorization: Bearer {token}
```

**响应示例：**
```json
{
  "code": 200,
  "data": {
    "room_id": "live_123456",
    "devices": {
      "camera": {
        "available": true,
        "active": false,
        "resolution": "1280x720",
        "fps": 30
      },
      "microphone": {
        "available": true,
        "active": false,
        "volume": 80,
        "sample_rate": 44100
      },
      "screen": {
        "available": true,
        "active": false,
        "sharing": false
      }
    },
    "network": {
      "upload_speed": "10 Mbps",
      "latency": "50ms",
      "packet_loss": "0%",
      "quality": "excellent"
    }
  }
}
```

### 4. 流媒体服务器回调接口

#### 推流开始回调
```http
POST /api/v1/live/publish/callback/on_publish
Content-Type: application/x-www-form-urlencoded

name=sk_abcdef123456&addr=192.168.1.100
```

#### 推流结束回调
```http
POST /api/v1/live/publish/callback/on_unpublish
Content-Type: application/x-www-form-urlencoded

name=sk_abcdef123456&addr=192.168.1.100
```

#### 推流状态变更回调
```http
POST /api/v1/live/publish/callback/on_stream_changed
Content-Type: application/json

{
  "stream_key": "sk_abcdef123456",
  "status": "live",
  "bitrate": 2000,
  "fps": 30,
  "viewers": 150
}
```

## 🎬 前端使用流程

### 1. 获取推流信息
```javascript
// 获取推流配置
const getPublishInfo = async (roomId) => {
  try {
    const response = await liveAPI.getPublishInfo(roomId)
    console.log('推流信息:', response.data)
    return response.data
  } catch (error) {
    console.error('获取推流信息失败:', error)
  }
}
```

### 2. 设备检测和准备
```javascript
// 检测摄像头
const testCamera = async (roomId) => {
  try {
    const response = await liveAPI.testDevice(roomId, {
      device_type: 'camera',
      test_type: 'detection'
    })
    return response.data.available
  } catch (error) {
    console.error('摄像头检测失败:', error)
    return false
  }
}

// 检测麦克风
const testMicrophone = async (roomId) => {
  try {
    const response = await liveAPI.testDevice(roomId, {
      device_type: 'microphone',
      test_type: 'detection'
    })
    return response.data.available
  } catch (error) {
    console.error('麦克风检测失败:', error)
    return false
  }
}
```

### 3. 开始推流
```javascript
// 开始直播流程
const startLiveStream = async (roomId) => {
  try {
    // 1. 获取推流信息
    const publishInfo = await getPublishInfo(roomId)
    
    // 2. 检测设备
    const cameraOK = await testCamera(roomId)
    const micOK = await testMicrophone(roomId)
    
    if (!cameraOK || !micOK) {
      throw new Error('设备检测失败')
    }
    
    // 3. 准备推流
    await liveAPI.preparePublish(roomId)
    
    // 4. 开始推流
    await liveAPI.startPublish(roomId)
    
    console.log('推流已开始')
    return publishInfo
  } catch (error) {
    console.error('开始推流失败:', error)
    throw error
  }
}
```

### 4. 推流质量控制
```javascript
// 更新推流质量
const updateStreamQuality = async (roomId, quality) => {
  try {
    await liveAPI.updateStreamQuality(roomId, {
      resolution: quality.resolution,
      bitrate: quality.bitrate,
      frame_rate: quality.frameRate,
      audio_bitrate: quality.audioBitrate
    })
    console.log('推流质量已更新')
  } catch (error) {
    console.error('更新推流质量失败:', error)
  }
}
```

### 5. 停止推流
```javascript
// 停止推流
const stopLiveStream = async (roomId) => {
  try {
    await liveAPI.stopPublish(roomId)
    console.log('推流已停止')
  } catch (error) {
    console.error('停止推流失败:', error)
  }
}
```

## 🔨 推流软件配置

### OBS Studio 配置
1. **设置** -> **推流**
2. **服务**: 自定义
3. **服务器**: `rtmp://localhost:1935/live`
4. **推流密钥**: 从API获取的 `stream_key`

### FFmpeg 推流命令
```bash
# 摄像头推流
ffmpeg -f v4l2 -i /dev/video0 -f alsa -i default -c:v libx264 -c:a aac -f flv rtmp://localhost:1935/live/YOUR_STREAM_KEY

# 文件推流
ffmpeg -re -i input.mp4 -c copy -f flv rtmp://localhost:1935/live/YOUR_STREAM_KEY

# 屏幕录制推流
ffmpeg -f x11grab -s 1920x1080 -i :0.0 -f pulse -i default -c:v libx264 -preset fast -c:a aac -f flv rtmp://localhost:1935/live/YOUR_STREAM_KEY
```

## 📱 移动端集成

### WebRTC 推流
```javascript
// 获取摄像头和麦克风
const getMediaStream = async () => {
  try {
    const stream = await navigator.mediaDevices.getUserMedia({
      video: { width: 1280, height: 720 },
      audio: true
    })
    return stream
  } catch (error) {
    console.error('获取媒体流失败:', error)
  }
}

// 使用 WebRTC 推流到 RTMP 服务器
const startWebRTCStream = async (roomId, stream) => {
  // 这里需要使用 WebRTC 到 RTMP 的转换服务
  // 例如使用 Kurento、Janus 或其他媒体服务器
}
```

## 🚀 部署配置

### 流媒体服务器配置
推荐使用 [SRS (Simple Realtime Server)](https://github.com/ossrs/srs) 或 [Node Media Server](https://github.com/illuspas/Node-Media-Server)

#### SRS 配置示例
```conf
# srs.conf
listen              1935;
max_connections      1000;
daemon               on;

http_server {
    enabled         on;
    listen          7080;
    dir             ./objs/nginx/html;
}

vhost __defaultVhost__ {
    http_hooks {
        enabled         on;
        on_publish      http://localhost:8098/api/v1/live/publish/callback/on_publish;
        on_unpublish    http://localhost:8098/api/v1/live/publish/callback/on_unpublish;
    }
    
    hls {
        enabled         on;
        hls_path        /data/hls;
        hls_fragment    10;
        hls_window      60;
    }
}
```

这样，您就有了完整的推流功能支持！主播可以通过这些接口获取推流地址、管理设备、控制推流状态，实现完整的直播推流功能。