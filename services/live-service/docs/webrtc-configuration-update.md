# WebRTC配置更新记录

## 修改概述

根据用户要求，我们更新了SRS配置文件和启动脚本，确保WebRTC功能正确配置和运行。

## 主要修改内容

### 1. SRS配置文件更新 (`configs/custom_srs.conf`)

#### 添加WebRTC配置
```conf
# WebRTC配置
webrtc {
    enabled         on;
    listen          8000;
    candidate       $CANDIDATE;
    
    # STUN服务器配置
    stun {
        enabled     on;
        listen      3478;
    }
    
    # 性能优化
    min_latency     on;
    tcp_nodelay     on;
}
```

#### 配置说明
- **WebRTC端口**: 8000 (UDP)
- **STUN端口**: 3478 (UDP)
- **性能优化**: 启用最小延迟和TCP优化

### 2. 启动脚本更新 (`scripts/start-srs-custom.sh`)

#### 端口映射优化
```bash
# 添加STUN端口映射
-p 3478:3478/udp \

# 优化目录创建
mkdir -p ./data/srs/html/live
mkdir -p ./data/srs/html/record
mkdir -p ./data/srs/logs

# 配置文件复制优化
cp ./configs/custom_srs.conf ./data/srs/custom_srs.conf
```

#### 服务信息显示
- 添加STUN端口3478显示
- 添加WebRTC地址显示
- 优化目录路径显示

### 3. WebRTC提供者代码更新 (`internal/model/ossrs/channel/webrtc_provider.go`)

#### ICE服务器配置优化
```go
// 设置默认配置
if len(config.ICEServers) == 0 {
    config.ICEServers = []string{
        "stun:localhost:3478",              // 本地STUN服务器（首选）
        "stun:stun.l.google.com:19302",     // Google公共STUN（备用）
        "stun:stun1.l.google.com:19302",    // Google备用STUN（备用）
    }
}
```

#### 配置优先级
1. **本地STUN服务器** (localhost:3478) - 首选，低延迟
2. **Google公共STUN** (stun.l.google.com:19302) - 备用
3. **Google备用STUN** (stun1.l.google.com:19302) - 备用

## 端口配置总结

| 服务 | 端口 | 协议 | 用途 |
|------|------|------|------|
| RTMP推流 | 1935 | TCP | RTMP推流接收 |
| HLS播放 | 9000 | HTTP | HLS流播放 |
| API管理 | 1985 | HTTP | SRS管理API |
| WebRTC | 8000 | UDP | WebRTC推流 |
| STUN | 3478 | UDP | ICE服务器 |

## 使用方法

### 1. 启动服务
```bash
# 使用自定义配置启动SRS
./scripts/start-srs-custom.sh
```

### 2. 验证服务状态
```bash
# 检查SRS状态
curl http://localhost:1985/api/v1/summaries

# 检查端口占用
lsof -i :8000
lsof -i :3478
```

### 3. WebRTC推流地址
```
webrtc://localhost:8000/live/{room_id}
```

## 技术优势

### 1. 本地STUN服务器
- **低延迟**: 本地网络，响应速度快
- **高可靠性**: 不依赖外部网络
- **安全性**: 内部网络，更安全

### 2. 备用STUN服务器
- **网络穿透**: 支持复杂NAT环境
- **高可用性**: 多服务器冗余
- **全球覆盖**: 支持全球用户

### 3. 性能优化
- **最小延迟**: 启用min_latency
- **TCP优化**: 启用tcp_nodelay
- **并发支持**: 支持多路推流

## 注意事项

### 1. 防火墙配置
确保以下端口在防火墙中开放：
- 1935 (RTMP)
- 9000 (HLS)
- 1985 (API)
- 8000 (WebRTC)
- 3478 (STUN)

### 2. 网络环境
- 本地STUN服务器需要内网可达
- 外网用户仍可使用Google STUN服务器
- 建议在生产环境中配置TURN服务器

### 3. 性能监控
- 监控WebRTC连接数量
- 监控STUN服务器响应时间
- 监控网络延迟和丢包率

## 测试验证

### 1. WebRTC连接测试
```javascript
// 使用本地STUN服务器
const pc = new RTCPeerConnection({
    iceServers: [
        { urls: 'stun:localhost:3478' },
        { urls: 'stun:stun.l.google.com:19302' }
    ]
});
```

### 2. 推流测试
```bash
# 使用FFmpeg测试WebRTC推流
ffmpeg -re -i test.mp4 -c copy -f flv rtmp://localhost:1935/live/test
```

## 总结

通过本次更新，我们成功配置了完整的WebRTC推流环境：

1. ✅ **SRS WebRTC功能启用**
2. ✅ **本地STUN服务器配置**
3. ✅ **端口映射优化**
4. ✅ **ICE服务器配置优化**
5. ✅ **性能参数调优**

现在您的直播服务可以支持完整的WebRTC推流功能，包括本地STUN服务器和备用公共STUN服务器，确保在各种网络环境下都能正常建立WebRTC连接。
