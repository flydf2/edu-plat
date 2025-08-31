# 实时RTMP推流功能说明

## 概述

为了提高视频推流的实时性，我们实现了改进的实时RTMP推流服务，主要优化包括：

1. 缩短数据块间隔时间（从1000ms减少到50ms）
2. 提高视频码率（从2.5Mbps提升到3Mbps）
3. 优化WebSocket连接处理
4. 改进错误处理和重试机制

## 技术实现

### 改进的实时RTMP推流服务

文件路径: `src/utils/improvedRealtimeRTMPStreamer.ts`

主要优化点：
- 数据块间隔: 50ms (原为1000ms)
- 视频码率: 3Mbps (原为2.5Mbps)
- 音频码率: 128kbps
- 重试间隔: 1秒 (原为2秒)
- WebSocket连接超时: 5秒

### 在LiveStudio中使用

LiveStudio.vue已更新为使用改进的实时RTMP推流服务：

```typescript
// 导入改进的服务
import { ImprovedRealtimeRTMPStreamer as RTMPStreamer } from '@/utils/improvedRealtimeRTMPStreamer'

// 配置优化参数
rtmpStreamerRef.value.setChunkInterval(50) // 50ms间隔提高实时性
rtmpStreamerRef.value.setVideoBitrate(3000000) // 3Mbps视频码率
rtmpStreamerRef.value.setAudioBitrate(128000) // 128kbps音频码率
```

## 测试页面

我们提供了专门的测试页面来验证改进的推流功能：

### 访问路径
- 改进的实时RTMP推流测试: `/improved-realtime-rtmp-stream-test`

### 测试功能
1. 可配置的数据块间隔（10ms-500ms）
2. 可配置的视频码率（500kbps-8Mbps）
3. 可配置的音频码率（64kbps-320kbps）
4. 实时视频预览
5. 详细的推流日志

## 性能优化说明

### 降低延迟
- 数据块间隔从1000ms减少到50ms，显著降低传输延迟
- 优化WebSocket连接处理，减少连接建立时间

### 提高质量
- 视频码率从2.5Mbps提升到3Mbps，提供更清晰的视频质量
- 保持128kbps音频码率以平衡音质和带宽

### 稳定性改进
- 缩短重试间隔到1秒，更快恢复连接
- 改进错误处理机制，提供更详细的错误信息

## 使用建议

### 实时性要求高的场景
- 使用50ms数据块间隔
- 使用3Mbps视频码率
- 确保网络带宽充足

### 网络带宽受限的场景
- 适当增加数据块间隔（如100ms-200ms）
- 降低视频码率（如2Mbps）
- 监控网络状况并动态调整参数

### 故障排除
1. 检查推流地址和密钥是否正确
2. 确认RTMP服务器是否正常运行
3. 检查防火墙设置是否阻止了推流端口
4. 查看浏览器控制台日志获取详细错误信息

## 注意事项

1. 更短的数据块间隔会增加服务器负载
2. 更高的视频码率需要更好的网络带宽
3. 某些浏览器可能不支持所有MIME类型，系统会自动降级
4. WebSocket连接失败时会自动切换到HTTP方式推流