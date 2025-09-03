# 推流功能开发指南

## 概述

本文档详细描述了直播平台推流功能的完整开发方案，包括后端API接口、前端集成方案、流媒体服务配置等。该功能支持主播通过摄像头进行实时推流直播。

## 目录

1. [功能概述](#功能概述)
2. [技术架构](#技术架构)
3. [后端API实现](#后端api实现)
4. [前端集成方案](#前端集成方案)
5. [流媒体服务配置](#流媒体服务配置)
6. [部署指南](#部署指南)
7. [测试指南](#测试指南)

## 功能概述

### 核心功能
- **推流管理**: 获取推流地址、开始/停止推流、推流状态监控
- **设备控制**: 摄像头和麦克风的启用/禁用控制
- **流质量设置**: 分辨率、码率、帧率等参数配置
- **实时监控**: 推流状态、连接质量、观看人数等数据监控
- **权限验证**: 确保只有房间主播才能进行推流操作

### 支持的推流协议
- **RTMP**: 主要推流协议，适用于OBS、XSplit等推流软件
- **WebRTC**: 浏览器内推流，支持摄像头直接推流
- **HLS**: HTTP Live Streaming，用于播放端

## 技术架构

### 系统架构图
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用      │    │   后端API服务   │    │  流媒体服务器   │
│                 │    │                 │    │                 │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │ 推流控制面板│ │───▶│ │推流处理器   │ │───▶│ │ RTMP服务器  │ │
│ └─────────────┘ │    │ └─────────────┘ │    │ └─────────────┘ │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │ 设备管理器  │ │───▶│ │设备控制服务 │ │    │ │ HLS分发器   │ │
│ └─────────────┘ │    │ └─────────────┘ │    │ └─────────────┘ │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │ 状态监控器  │ │◀───│ │状态管理服务 │ │◀───│ │ 状态回调器  │ │
│ └─────────────┘ │    │ └─────────────┘ │    │ └─────────────┘ │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 技术栈
- **后端**: Go + Gin + GORM + JWT
- **前端**: Vue 3 + TypeScript + WebRTC API
- **流媒体**: SRS (Simple Realtime Server) 或 FFmpeg
- **协议**: RTMP (推流) + HLS (播放) + WebRTC (浏览器推流)

## 后端API实现

### 1. 推流处理器 (PublishHandler)

#### 文件位置
```
services/live-service/internal/handler/publish_handler.go
```

#### 核心结构
```go
type PublishHandler struct {
    liveRoomService     service.LiveRoomService
    streamServerService service.StreamServerService
    cfg                 *config.Config
}
```

#### 主要API接口

##### 1.1 获取推流信息
```
GET /api/v1/live/publish/{roomId}/info
```

**功能描述**: 获取指定直播间的推流配置信息

**响应示例**:
``json
{
  "code": 200,
  "message": "success",
  "data": {
    "room_id": "1234567890",
    "stream_key": "sk_1234567890_abcdef",
    "push_url": "rtmp://localhost:1935/live/sk_1234567890_abcdef",
    "play_urls": {
      "rtmp": "rtmp://localhost:1935/live/1234567890",
      "hls": "http://localhost:8098/live/1234567890/index.m3u8",
      "flv": "http://localhost:7080/flv/1234567890"
    },
    "status": "created",
    "settings": {
      "resolution": "1280x720",
      "bitrate": 2000,
      "frame_rate": 30,
      "audio_bitrate": 128
    }
  }
}
```

##### 1.2 开始推流
```
POST /api/v1/live/publish/{roomId}/start
```

**请求体**:
```json
{
  "settings": {
    "resolution": "1280x720",
    "bitrate": 2000,
    "frame_rate": 30,
    "audio_bitrate": 128
  }
}
```

##### 1.3 停止推流
```
POST /api/v1/live/publish/{roomId}/stop
```

##### 1.4 推流状态检查
```
GET /api/v1/live/publish/{roomId}/status
```

##### 1.5 设备测试
```
POST /api/v1/live/publish/{roomId}/device/test
```

**请求体**:
```json
{
  "device_type": "camera",
  "device_id": "default",
  "test_duration": 5
}
```

### 2. 数据模型定义

```go
type PublishInfoResponse struct {
    RoomID       string                 `json:"room_id"`
    StreamKey    string                 `json:"stream_key"`
    PushURL      string                 `json:"push_url"`
    PlayURLs     map[string]string      `json:"play_urls"`
    Status       string                 `json:"status"`
    Settings     StreamSettings         `json:"settings"`
    ServerConfig StreamServerConfig     `json:"server_config"`
}

type StreamSettings struct {
    Resolution   string `json:"resolution"`
    Bitrate      int    `json:"bitrate"`
    FrameRate    int    `json:"frame_rate"`
    AudioBitrate int    `json:"audio_bitrate"`
}
```

## 前端集成方案

### 1. API接口定义

#### 文件位置
```
frontend-live/src/api/publish.ts
```

#### 接口实现
```typescript
import { liveRequest } from './live'

// 推流信息接口
export interface PublishInfo {
  room_id: string
  stream_key: string
  push_url: string
  play_urls: {
    rtmp: string
    hls: string
    flv: string
  }
  status: string
  settings: StreamSettings
}

export interface StreamSettings {
  resolution: string
  bitrate: number
  frame_rate: number
  audio_bitrate: number
}

// 推流API
export const publishAPI = {
  // 获取推流信息
  getPublishInfo: (roomId: string) => {
    return liveRequest.get<PublishInfo>(`/publish/${roomId}/info`)
  },

  // 开始推流
  startPublish: (roomId: string, settings?: Partial<StreamSettings>) => {
    return liveRequest.post(`/publish/${roomId}/start`, { settings })
  },

  // 停止推流
  stopPublish: (roomId: string) => {
    return liveRequest.post(`/publish/${roomId}/stop`)
  },

  // 获取推流状态
  getPublishStatus: (roomId: string) => {
    return liveRequest.get(`/publish/${roomId}/status`)
  },

  // 设备测试
  testDevice: (roomId: string, params: DeviceTestParams) => {
    return liveRequest.post(`/publish/${roomId}/device/test`, params)
  }
}
```

### 2. 推流控制组件实现要点

#### 2.1 推流控制面板
- 推流状态显示和控制
- 推流设置配置（分辨率、码率、帧率）
- 实时状态监控
- 时长计时功能

#### 2.2 设备管理组件
- 摄像头和麦克风设备列表
- 设备测试功能
- 实时预览
- 音频级别监控

### 3. WebRTC推流支持

#### WebRTC推流服务类
```typescript
export class WebRTCStreamService {
  private pc: RTCPeerConnection | null = null
  private localStream: MediaStream | null = null
  private isStreaming = false

  // 初始化推流
  async initializeStream(constraints: MediaStreamConstraints) {
    this.localStream = await navigator.mediaDevices.getUserMedia(constraints)
    this.pc = new RTCPeerConnection({
      iceServers: [{ urls: 'stun:stun.l.google.com:19302' }]
    })
    // 添加媒体轨道
    this.localStream.getTracks().forEach(track => {
      if (this.pc && this.localStream) {
        this.pc.addTrack(track, this.localStream)
      }
    })
    return this.localStream
  }

  // 开始/停止推流方法
  async startStreaming() { /* 实现推流逻辑 */ }
  async stopStreaming() { /* 实现停止逻辑 */ }
}
```

## 流媒体服务配置

### 1. SRS配置 (推荐)

#### Docker安装
```bash
docker pull ossrs/srs:4
docker run --rm -it -p 1935:1935 -p 1985:1985 -p 7080:7080 ossrs/srs:4
```

#### SRS配置文件要点
```conf
listen              1935;
max_connections      1000;

vhost __defaultVhost__ {
    hls {
        enabled         on;
        hls_path        ./objs/nginx/html;
        hls_fragment    10;
        hls_window      60;
    }
    
    publish {
        auth_required   on;
        auth_url        http://localhost:8098/api/v1/live/auth/publish;
    }
}
```

### 2. 配置文件设置

#### live-service配置 (config.yaml)
```yaml
live_stream:
  rtmp_port: 1935
  hls_path: /data/hls
  record_path: /data/records
  max_duration: 14400
  segment_duration: 10
  rtmp_server_url: rtmp://localhost:1935/live
  hls_server_url: http://localhost:7080
```

## 测试指南

### 1. 测试环境准备

#### 服务启动
1. 启动SRS流媒体服务器：
   ```bash
   # 使用Docker启动SRS服务器
   docker run -d \
       --name srs-server \
       --restart unless-stopped \
       -p 1935:1935 \
       -p 1985:1985 \
       -p 7080:8080 \
       -p 8000:8000/udp \
       ossrs/srs:4
   ```

2. 启动直播服务：
   ```bash
   # 启动直播服务
   cd /System/Volumes/Data/webcode/service-edt-plat/services/live-service
   go run cmd/http/main.go
   ```

### 2. 推流功能测试

#### 2.1 创建测试直播间
使用有效的JWT Token创建测试直播间：
```bash
curl -X POST "http://localhost:8098/api/v1/live/rooms" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "推流测试直播间", "description": "用于测试推流功能", "category": "测试"}'
```

#### 2.2 获取推流信息
获取创建的直播间的推流信息：
```bash
curl -X GET "http://localhost:8098/api/v1/live/publish/{roomId}/info" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### 2.3 FFmpeg推流测试
使用FFmpeg推送测试视频流：
```bash
ffmpeg -f lavfi -i testsrc=size=1280x720:rate=30 \
  -vcodec libx264 -tune zerolatency -preset ultrafast -t 30 \
  -f flv rtmp://localhost:1935/live/{推流地址}
```

#### 2.4 OBS Studio推流测试
1. 下载并安装OBS Studio (https://obsproject.com/)
2. 打开OBS Studio
3. 点击"设置" -> "推流"
4. 选择服务为"自定义"
5. 服务器地址填写: `rtmp://localhost:1935/live`
6. 串流密钥填写: `{stream_key}`
7. 点击"应用"和"确定"
8. 在OBS中添加一个视频源（可以是摄像头或屏幕捕获）
9. 点击"开始推流"按钮

### 3. 播放功能测试

#### 3.1 RTMP播放测试
使用支持RTMP的播放器（如VLC）播放：
- 播放地址: `rtmp://localhost:1935/live/{roomId}`

#### 3.2 HLS播放测试
使用支持HLS的播放器或浏览器播放：
- 播放地址: `http://localhost:7080/live/{推流密钥}.m3u8`

### 4. 验证测试结果

#### 4.1 服务日志检查
检查SRS服务器日志确认推流处理：
```bash
docker logs srs-server | grep -i publish
```

#### 4.2 HLS文件生成检查
检查HLS文件是否成功生成：
```bash
docker exec srs-server ls -la /usr/local/srs/objs/nginx/html/live/
```

#### 4.3 播放列表验证
验证HLS播放列表可访问性：
```bash
curl -I http://localhost:7080/live/{推流密钥}.m3u8
```

### 5. 常见问题排查

#### 5.1 推流失败
- 检查RTMP服务器是否正常运行
- 验证推流地址和密钥是否正确
- 检查网络连接和防火墙设置
- 查看SRS服务器日志获取详细错误信息

#### 5.2 播放失败
- 检查HLS文件是否已生成
- 验证播放地址可访问性
- 检查CORS配置是否正确
- 查看浏览器控制台错误信息

#### 5.3 权限验证失败
- 验证JWT Token是否有效
- 检查Token是否过期
- 确认用户是否有权限管理该直播间

## 部署指南

### 1. 服务启动顺序
1. 启动流媒体服务器 (SRS)
2. 启动直播服务后端
3. 启动前端应用

### 2. 端口配置
- **1935**: RTMP推流端口
- **7080**: HLS播放端口
- **8098**: 直播服务API端口
- **1985**: SRS管理API端口

### 3. 权限配置
- 确保摄像头和麦克风访问权限
- 配置HTTPS (生产环境必需，WebRTC要求)
- 设置CORS跨域策略

## 开发注意事项

1. **安全性**: 实施推流权限验证，防止未授权推流
2. **性能优化**: 合理设置码率和分辨率，避免服务器过载
3. **兼容性**: 测试不同浏览器和设备的兼容性
4. **错误处理**: 完善的错误处理和用户提示
5. **监控**: 实时监控推流状态和质量指标

## 相关文档

- [frontend-api-reference.md](./frontend-api-reference.md) - 前端API完整参考
- [api-live-ts-backup.ts](./api-live-ts-backup.ts) - Live API备份
- [api-user-ts-backup.ts](./api-user-ts-backup.ts) - User API备份

---

**文档版本**: v1.0  
**创建时间**: 2024-01-01  
**更新时间**: 2024-01-01  
**维护者**: 直播平台开发团队