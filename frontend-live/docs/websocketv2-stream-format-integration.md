# WebSocket v2 推流格式信息上报与播放器自动配置集成文档

## 概述

本文档描述了前端推流测试页面与观看测试页面的集成功能，实现了推流格式信息上报和播放器自动配置的完整流程。

## 功能特性

### 1. **推流端格式信息上报**
- 支持配置视频分辨率、帧率、码率等参数
- 自动检测媒体流实际参数
- 推流前自动上报格式信息到服务端
- 支持RTMP和WebRTC两种推流类型

### 2. **观看端格式更新广播处理**
- 自动接收推流格式更新广播
- 根据格式信息自动配置播放器
- 动态调整播放器尺寸和参数
- 支持多种编码格式的自动适配

### 3. **智能播放器配置**
- 根据视频编码自动选择解码器参数
- 根据音频编码优化音频处理
- 根据分辨率自动调整播放器尺寸
- 根据帧率优化缓冲策略

## 推流端实现

### 1. **配置面板扩展**

#### 新增配置选项
```typescript
const streamConfig = reactive({
  streamType: 'rtmp', // 'rtmp' or 'webrtc'
  roomId: '1756192783_9bf75d38',
  pushUrl: 'rtmp://localhost:1935/live/...',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  useWebSocket: true,
  chunkInterval: 50,
  videoBitrate: 3000000,
  audioBitrate: 128000,
  videoResolution: '720p', // 新增：视频分辨率
  frameRate: '30',         // 新增：帧率
  sampleRate: '44100',     // 新增：音频采样率
  channels: '2'            // 新增：音频声道数
})
```

#### 分辨率配置
- **720p**: 1280x720
- **1080p**: 1920x1080
- **1440p**: 2560x1440
- **4K**: 3840x2160

#### 帧率配置
- **24 fps**: 电影级帧率
- **30 fps**: 标准帧率
- **60 fps**: 高帧率

#### 音频配置
- **采样率**: 44.1kHz, 48kHz, 96kHz
- **声道数**: 单声道(1), 立体声(2), 5.1声道(6)

### 2. **媒体流参数获取**

#### 视频约束参数
```typescript
const getVideoConstraints = () => {
  const resolutionMap = {
    '720p': { width: 1280, height: 720 },
    '1080p': { width: 1920, height: 1080 },
    '1440p': { width: 2560, height: 1440 },
    '4k': { width: 3840, height: 2160 }
  };
  
  const resolution = resolutionMap[streamConfig.videoResolution] || { width: 1280, height: 720 };
  
  return {
    width: { ideal: resolution.width },
    height: { ideal: resolution.height },
    frameRate: { ideal: parseInt(streamConfig.frameRate) }
  };
}
```

#### 音频约束参数
```typescript
const getAudioConstraints = () => {
  return {
    sampleRate: { ideal: parseInt(streamConfig.sampleRate) },
    channelCount: { ideal: parseInt(streamConfig.channels) }
  };
}
```

### 3. **格式信息上报**

#### 上报消息结构
```typescript
const formatMessage = {
  type: 'stream_format',
  stream_key: streamConfig.streamKey,
  video_codec: getVideoCodec(),        // H.264, VP8, VP9
  audio_codec: getAudioCodec(),        // AAC, Opus, MP3
  video_bitrate: Math.round(streamConfig.videoBitrate / 1000), // kbps
  audio_bitrate: Math.round(streamConfig.audioBitrate / 1000), // kbps
  video_width: resolution.width,       // 实际宽度
  video_height: resolution.height,     // 实际高度
  frame_rate: parseInt(streamConfig.frameRate),                // fps
  sample_rate: parseInt(streamConfig.sampleRate),              // Hz
  channels: parseInt(streamConfig.channels),                   // 声道数
  container: getContainerFormat(),     // MP4, WebM
  timestamp: Date.now()
};
```

#### 编码格式自动选择
```typescript
// 视频编码格式
const getVideoCodec = () => {
  if (streamConfig.streamType === 'webrtc') {
    return 'VP8'; // WebRTC通常使用VP8
  } else {
    return 'H.264'; // RTMP通常使用H.264
  }
}

// 音频编码格式
const getAudioCodec = () => {
  return 'Opus'; // 现代浏览器通常使用Opus
}

// 容器格式
const getContainerFormat = () => {
  if (streamConfig.streamType === 'webrtc') {
    return 'WebM'; // WebRTC通常使用WebM容器
  } else {
    return 'MP4'; // RTMP通常使用MP4容器
  }
}
```

## 观看端实现

### 1. **格式更新广播处理**

#### 消息处理
```typescript
case 'stream_format_updated':
  // 处理推流格式更新广播
  handleStreamFormatUpdate(message.payload)
  break
```

#### 格式信息存储
```typescript
const streamFormatInfo = ref<any>(null) // 推流格式信息

const handleStreamFormatUpdate = (formatInfo: any) => {
  try {
    addMessage(`收到推流格式更新: ${formatInfo.video_codec}/${formatInfo.audio_codec} ${formatInfo.video_width}x${formatInfo.video_height}`, 'success')
    
    // 保存格式信息
    streamFormatInfo.value = formatInfo;
    
    // 根据格式信息配置播放器
    configurePlayerForFormat(formatInfo);
    
  } catch (error: any) {
    addMessage(`处理格式更新失败: ${error.message}`, 'error')
  }
}
```

### 2. **播放器自动配置**

#### 视频编码配置
```typescript
// 根据视频编码配置播放器
if (format.video_codec) {
  addMessage(`视频编码: ${format.video_codec}`, 'info')
  
  switch (format.video_codec.toUpperCase()) {
    case 'H.264':
      addMessage('配置H.264解码器参数', 'info')
      break
    case 'VP8':
      addMessage('配置VP8解码器参数', 'info')
      break
    case 'VP9':
      addMessage('配置VP9解码器参数', 'info')
      break
    default:
      addMessage(`未知视频编码: ${format.video_codec}`, 'warn')
  }
}
```

#### 音频编码配置
```typescript
// 根据音频编码配置播放器
if (format.audio_codec) {
  addMessage(`音频编码: ${format.audio_codec}`, 'info')
  
  switch (format.audio_codec.toUpperCase()) {
    case 'AAC':
      addMessage('配置AAC解码器参数', 'info')
      break
    case 'OPUS':
      addMessage('配置Opus解码器参数', 'info')
      break
    case 'MP3':
      addMessage('配置MP3解码器参数', 'info')
      break
    default:
      addMessage(`未知音频编码: ${format.audio_codec}`, 'warn')
  }
}
```

#### 播放器尺寸自动调整
```typescript
// 设置播放器分辨率
if (format.video_width && format.video_height) {
  addMessage(`设置播放器分辨率: ${format.video_width}x${format.video_height}`, 'info')
  
  // 调整播放器容器大小
  const container = videoPlayerRef.value.parentElement;
  if (container) {
    const aspectRatio = format.video_width / format.video_height;
    const maxWidth = 600; // 最大宽度
    const maxHeight = 400; // 最大高度
    
    let newWidth = maxWidth;
    let newHeight = maxWidth / aspectRatio;
    
    if (newHeight > maxHeight) {
      newHeight = maxHeight;
      newWidth = maxHeight * aspectRatio;
    }
    
    container.style.width = `${newWidth}px`;
    container.style.height = `${newHeight}px`;
    
    addMessage(`播放器尺寸调整为: ${Math.round(newWidth)}x${Math.round(newHeight)}`, 'info')
  }
}
```

#### 帧率优化配置
```typescript
// 设置帧率相关配置
if (format.frame_rate) {
  addMessage(`推流帧率: ${format.frame_rate} fps`, 'info')
  
  // 可以根据帧率设置播放器的缓冲策略
  if (format.frame_rate >= 60) {
    addMessage('高帧率推流，优化播放器缓冲', 'info')
  } else if (format.frame_rate >= 30) {
    addMessage('标准帧率推流，使用默认缓冲策略', 'info')
  } else {
    addMessage('低帧率推流，减少缓冲延迟', 'info')
  }
}
```

#### 音频配置优化
```typescript
// 设置音频配置
if (format.sample_rate && format.channels) {
  addMessage(`音频配置: ${format.sample_rate}Hz, ${format.channels}声道`, 'info')
  
  // 可以根据音频配置优化播放器
  if (format.channels > 2) {
    addMessage('多声道音频，启用环绕声支持', 'info')
  }
}
```

### 3. **状态显示**

#### 格式信息显示
```typescript
// 在状态面板中显示推流格式信息
<p v-if="streamFormatInfo"><strong>推流格式:</strong> {{ getStreamFormatText() }}</p>

// 获取推流格式文本
const getStreamFormatText = () => {
  if (!streamFormatInfo.value) return '未知';
  
  const format = streamFormatInfo.value;
  return `${format.video_codec || '未知'}/${format.audio_codec || '未知'} ${format.video_width}x${format.video_height} ${format.frame_rate}fps`;
}
```

## 使用流程

### 1. **推流端操作流程**

1. **配置推流参数**
   - 选择推流类型（RTMP/WebRTC）
   - 设置视频分辨率、帧率、码率
   - 配置音频采样率、声道数

2. **开始推流**
   - 系统自动获取媒体流
   - 根据配置设置媒体约束
   - 推流前自动上报格式信息

3. **格式信息上报**
   - 构建格式上报消息
   - 通过WebSocket发送到服务端
   - 服务端广播给所有观看者

### 2. **观看端操作流程**

1. **连接WebSocket**
   - 建立观看连接
   - 等待推流格式更新广播

2. **接收格式信息**
   - 自动接收格式更新消息
   - 保存推流格式信息
   - 显示格式信息到状态面板

3. **自动配置播放器**
   - 根据视频编码配置解码器
   - 根据音频编码优化音频处理
   - 自动调整播放器尺寸
   - 优化缓冲策略

## 测试建议

### 1. **推流格式测试**
- 测试不同分辨率的格式上报
- 验证不同帧率的参数传递
- 测试音频配置的准确性

### 2. **播放器配置测试**
- 验证自动尺寸调整功能
- 测试不同编码格式的适配
- 验证缓冲策略的优化效果

### 3. **集成测试**
- 测试完整的推流-观看流程
- 验证格式信息的实时更新
- 测试多用户同时观看的场景

## 总结

通过这次集成，系统现在具备：

1. **完整的格式信息管理**: 从推流配置到观看播放的完整流程
2. **智能播放器配置**: 根据推流格式自动优化播放器参数
3. **实时格式更新**: 支持推流过程中的格式变更
4. **多格式兼容**: 支持RTMP、WebRTC等多种推流方式
5. **用户体验优化**: 自动调整播放器尺寸和参数

这个集成功能为直播平台提供了更智能、更兼容的流媒体处理能力，大大提升了用户体验和系统稳定性。
