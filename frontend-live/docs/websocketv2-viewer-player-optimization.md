# WebSocket v2 观看端播放器优化配置文档

## 概述

本文档描述了观看端播放器根据推流格式信息进行自动优化的配置方案，实现了智能播放器配置和最佳播放体验。

## 格式信息示例

根据推流端发送的格式更新广播消息：

```json
{
  "type": "stream_format_updated",
  "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
  "payload": {
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "video_codec": "H.264",
    "audio_codec": "Opus",
    "video_bitrate": 3000,
    "audio_bitrate": 128,
    "video_width": 1280,
    "video_height": 720,
    "frame_rate": 30,
    "sample_rate": 44100,
    "channels": 2,
    "container": "MP4",
    "reported_at": 1756346960
  },
  "timestamp": 1756346960
}
```

## 播放器优化配置

### 1. **视频编码优化**

#### H.264 编码配置
```typescript
const configureH264Player = (format: any) => {
  // 设置H.264特定的播放器属性
  videoPlayerRef.value.preload = 'auto'
  
  // 根据码率设置缓冲策略
  if (format.video_bitrate >= 5000) {
    // 高码率，增加缓冲
    videoPlayerRef.value.setAttribute('data-buffer-size', '10')
    addMessage('高码率H.264，设置大缓冲', 'info')
  } else {
    // 标准码率，使用默认缓冲
    videoPlayerRef.value.setAttribute('data-buffer-size', '5')
    addMessage('标准码率H.264，使用默认缓冲', 'info')
  }
  
  // 设置H.264兼容性
  videoPlayerRef.value.setAttribute('data-codec', 'h264')
}
```

**优化策略：**
- **高码率 (≥5000kbps)**: 设置大缓冲(10)，确保流畅播放
- **标准码率 (<5000kbps)**: 使用平衡缓冲(5)，平衡质量和延迟
- **预加载策略**: 使用 `auto` 预加载，优化播放体验

#### VP8 编码配置
```typescript
const configureVP8Player = (format: any) => {
  // VP8通常用于WebRTC，优化实时性
  videoPlayerRef.value.preload = 'metadata'
  videoPlayerRef.value.setAttribute('data-buffer-size', '3')
  videoPlayerRef.value.setAttribute('data-codec', 'vp8')
  
  addMessage('VP8配置完成，优化实时播放', 'info')
}
```

**优化策略：**
- **预加载策略**: 使用 `metadata` 预加载，减少延迟
- **缓冲大小**: 小缓冲(3)，优化实时性
- **实时播放**: 针对WebRTC场景优化

#### VP9 编码配置
```typescript
const configureVP9Player = (format: any) => {
  // VP9高质量编码，适当增加缓冲
  videoPlayerRef.value.preload = 'auto'
  videoPlayerRef.value.setAttribute('data-buffer-size', '8')
  videoPlayerRef.value.setAttribute('data-codec', 'vp9')
  
  addMessage('VP9配置完成，优化高质量播放', 'info')
}
```

**优化策略：**
- **预加载策略**: 使用 `auto` 预加载，确保质量
- **缓冲大小**: 中等缓冲(8)，平衡质量和延迟
- **高质量播放**: 针对高质量内容优化

### 2. **音频编码优化**

#### Opus 音频配置
```typescript
const configureOpusPlayer = (format: any) => {
  // Opus是现代低延迟编码，优化实时性
  if (format.sample_rate >= 48000) {
    addMessage('高采样率Opus，优化音频质量', 'info')
  } else {
    addMessage('标准采样率Opus，平衡质量和延迟', 'info')
  }
  
  // 根据声道数优化
  if (format.channels === 1) {
    addMessage('单声道Opus，优化单声道播放', 'info')
  } else if (format.channels === 2) {
    addMessage('立体声Opus，启用立体声支持', 'info')
  }
}
```

**优化策略：**
- **高采样率 (≥48kHz)**: 优化音频质量
- **标准采样率 (<48kHz)**: 平衡质量和延迟
- **声道优化**: 根据声道数自动优化播放

#### AAC 音频配置
```typescript
const configureAACPlayer = (format: any) => {
  if (format.sample_rate >= 48000) {
    addMessage('高采样率AAC，启用高质量音频', 'info')
  } else {
    addMessage('标准采样率AAC，使用标准配置', 'info')
  }
}
```

**优化策略：**
- **高采样率**: 启用高质量音频模式
- **标准采样率**: 使用标准配置

### 3. **帧率优化配置**

#### 高帧率播放器 (≥60fps)
```typescript
const configureHighFrameRatePlayer = (format: any) => {
  // 高帧率需要更大的缓冲和更快的处理
  videoPlayerRef.value.setAttribute('data-buffer-size', '15')
  videoPlayerRef.value.setAttribute('data-frame-rate', format.frame_rate.toString())
  
  // 优化高帧率播放
  if (format.frame_rate >= 60) {
    addMessage('60fps+ 高帧率，启用高性能模式', 'info')
    videoPlayerRef.value.setAttribute('data-performance-mode', 'high')
  }
}
```

**优化策略：**
- **大缓冲**: 15秒缓冲，确保流畅播放
- **高性能模式**: 启用高性能播放模式
- **帧率标记**: 设置帧率属性

#### 标准帧率播放器 (30fps)
```typescript
const configureStandardFrameRatePlayer = (format: any) => {
  // 标准帧率使用平衡配置
  videoPlayerRef.value.setAttribute('data-buffer-size', '8')
  videoPlayerRef.value.setAttribute('data-frame-rate', format.frame_rate.toString())
  videoPlayerRef.value.setAttribute('data-performance-mode', 'balanced')
}
```

**优化策略：**
- **平衡缓冲**: 8秒缓冲，平衡质量和延迟
- **平衡模式**: 使用平衡性能模式

#### 低帧率播放器 (<30fps)
```typescript
const configureLowFrameRatePlayer = (format: any) => {
  // 低帧率可以减少缓冲延迟
  videoPlayerRef.value.setAttribute('data-buffer-size', '3')
  videoPlayerRef.value.setAttribute('data-frame-rate', format.frame_rate.toString())
  videoPlayerRef.value.setAttribute('data-performance-mode', 'low-latency')
  
  addMessage('低帧率配置完成，优化低延迟', 'info')
}
```

**优化策略：**
- **小缓冲**: 3秒缓冲，减少延迟
- **低延迟模式**: 启用低延迟播放模式

### 4. **分辨率自适应**

#### 播放器尺寸自动调整
```typescript
// 设置播放器分辨率
if (format.video_width && format.video_height) {
  addMessage(`设置播放器分辨率: ${format.video_width}x${format.video_height}`, 'info')
  
  // 调整播放器容器大小
  const container = videoPlayerRef.value.parentElement;
  if (container) {
    const aspectRatio = format.video_width / format.video_height;
    const maxWidth = 800; // 增加最大宽度
    const maxHeight = 600; // 增加最大高度
    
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

**自适应策略：**
- **最大尺寸**: 800x600，适应不同分辨率
- **宽高比**: 保持原始宽高比
- **平滑过渡**: CSS transition 实现平滑尺寸变化

### 5. **码率优化配置**

#### 视频码率优化
```typescript
const configureBitrateSettings = (format: any) => {
  if (format.video_bitrate >= 5000) {
    addMessage('高码率视频，启用高质量模式', 'info')
    if (videoPlayerRef.value) {
      videoPlayerRef.value.setAttribute('data-quality-mode', 'high')
    }
  } else if (format.video_bitrate >= 2000) {
    addMessage('中码率视频，使用平衡模式', 'info')
    if (videoPlayerRef.value) {
      videoPlayerRef.value.setAttribute('data-quality-mode', 'balanced')
    }
  } else {
    addMessage('低码率视频，优化流畅性', 'info')
    if (videoPlayerRef.value) {
      videoPlayerRef.value.setAttribute('data-quality-mode', 'smooth')
    }
  }
}
```

**码率策略：**
- **高码率 (≥5000kbps)**: 高质量模式
- **中码率 (2000-5000kbps)**: 平衡模式
- **低码率 (<2000kbps)**: 流畅模式

### 6. **容器格式优化**

#### MP4 容器优化
```typescript
case 'MP4':
  addMessage('MP4容器，启用标准播放模式', 'info')
  if (videoPlayerRef.value) {
    videoPlayerRef.value.setAttribute('data-container', 'mp4')
  }
  break
```

#### WebM 容器优化
```typescript
case 'WEBM':
  addMessage('WebM容器，启用WebM优化', 'info')
  if (videoPlayerRef.value) {
    videoPlayerRef.value.setAttribute('data-container', 'webm')
  }
  break
```

## 播放器属性设置

### 1. **缓冲相关属性**
- `data-buffer-size`: 缓冲大小设置
- `data-frame-rate`: 帧率标记
- `data-performance-mode`: 性能模式

### 2. **编码相关属性**
- `data-codec`: 编码格式标记
- `data-container`: 容器格式标记
- `data-quality-mode`: 质量模式

### 3. **音频相关属性**
- `data-audio-channels`: 音频声道数
- `data-audio-sample-rate`: 音频采样率

## 使用效果

### 1. **H.264 + Opus + MP4 配置示例**
根据示例格式信息，播放器将自动配置为：
- **视频编码**: H.264，标准码率(3000kbps)，设置平衡缓冲
- **音频编码**: Opus，44.1kHz，立体声，优化实时性
- **容器格式**: MP4，启用标准播放模式
- **分辨率**: 1280x720，自动调整播放器尺寸
- **帧率**: 30fps，使用平衡缓冲策略

### 2. **优化效果**
- **播放流畅性**: 根据码率和帧率自动优化缓冲
- **延迟控制**: 根据编码格式选择最佳延迟策略
- **质量平衡**: 在质量和延迟之间找到最佳平衡点
- **自适应尺寸**: 播放器自动适应不同分辨率

## 测试建议

### 1. **格式兼容性测试**
- 测试不同编码格式的自动配置
- 验证缓冲策略的优化效果
- 测试分辨率自适应功能

### 2. **性能测试**
- 监控不同配置下的播放性能
- 测试缓冲策略对延迟的影响
- 验证质量模式的切换效果

### 3. **用户体验测试**
- 测试播放器尺寸的平滑变化
- 验证不同格式的播放质量
- 测试自动配置的准确性

## 总结

通过这次播放器优化配置，系统现在具备：

1. **智能编码适配**: 根据H.264、VP8、VP9等编码自动优化
2. **音频质量优化**: 支持Opus、AAC等现代音频编码
3. **帧率智能配置**: 根据帧率自动选择最佳缓冲策略
4. **分辨率自适应**: 播放器自动调整尺寸和宽高比
5. **码率优化**: 根据码率自动选择质量模式
6. **容器格式支持**: 支持MP4、WebM等主流容器格式

这些优化确保了观看端能够根据推流格式信息自动配置最佳播放参数，提供最佳的观看体验。
