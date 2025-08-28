# WebSocket v2 推流器格式兼容性更新文档

## 概述

本文档记录了 `improvedRealtimeRTMPStreamer.ts` 的更新，解决了视频流格式兼容性问题，确保录制的视频流能够正确播放。

## 问题分析

### 1. **原始问题**
用户遇到错误：`"The media resource indicated by the src attribute or assigned media provider object was not suitable"`

### 2. **问题原因**
- **格式不匹配**: 录制的WebM格式与播放器期望的MP4格式不匹配
- **编码器不支持**: 浏览器可能不支持VP9或Opus编码
- **MIME类型错误**: 在创建Blob时使用了错误的MIME类型

### 3. **原始录制格式**
```typescript
// 之前的配置
const options = {
  mimeType: 'video/webm;codecs=vp9,opus', // 使用WebM格式
  videoBitsPerSecond: this.videoBitrate,
  audioBitsPerSecond: this.audioBitrate
};
```

## 解决方案

### 1. **智能格式选择**

#### 新的格式选择策略
```typescript
// 配置MediaRecorder - 优先使用更兼容的格式
const options = {
  mimeType: '', // 先不设置，让浏览器自动选择最佳格式
  videoBitsPerSecond: this.videoBitrate,
  audioBitsPerSecond: this.audioBitrate
};

// 按优先级尝试不同的MIME类型，优先选择更兼容的格式
const preferredTypes = [
  'video/webm;codecs=vp8,opus',  // VP8 + Opus，兼容性最好
  'video/webm;codecs=h264,opus', // H.264 + Opus，兼容性好
  'video/webm;codecs=vp9,opus',  // VP9 + Opus，质量高但兼容性稍差
  'video/webm',                   // 纯WebM，让浏览器自动选择编码器
  'video/mp4'                     // MP4格式
];
```

#### 格式优先级说明
1. **VP8 + Opus**: 兼容性最好，几乎所有现代浏览器都支持
2. **H.264 + Opus**: 兼容性好，H.264是广泛支持的视频编码
3. **VP9 + Opus**: 质量高但兼容性稍差
4. **纯WebM**: 让浏览器自动选择最佳编码器
5. **MP4**: 作为最后的备用选项

### 2. **动态格式检测**

#### 新增方法
```typescript
/**
 * 获取当前使用的录制格式
 */
getRecordingFormat(): string {
  if (this.mediaRecorder) {
    return this.mediaRecorder.mimeType || 'unknown';
  }
  return 'unknown';
}

/**
 * 获取录制格式的MIME类型（用于播放）
 */
getRecordingMimeType(): string {
  const format = this.getRecordingFormat();
  
  // 根据录制格式返回对应的MIME类型
  if (format.includes('webm')) {
    if (format.includes('vp8')) {
      return 'video/webm;codecs=vp8,opus';
    } else if (format.includes('vp9')) {
      return 'video/webm;codecs=vp9,opus';
    } else if (format.includes('h264')) {
      return 'video/webm;codecs=h264,opus';
    } else {
      return 'video/webm';
    }
  } else if (format.includes('mp4')) {
    return 'video/mp4';
  }
  
  // 默认返回WebM格式
  return 'video/webm';
}
```

### 3. **播放端格式识别**

#### 智能MIME类型检测
```typescript
// 根据实际数据内容动态确定MIME类型
let mimeType = 'video/webm'; // 默认使用WebM

// 检查数据头部，尝试识别格式
const header = new Uint8Array(buffer.slice(0, 12));
const headerStr = Array.from(header).map(b => String.fromCharCode(b)).join('');

if (headerStr.startsWith('ftyp')) {
  // MP4格式的特征
  mimeType = 'video/mp4';
} else if (headerStr.startsWith('RIFF') && headerStr.includes('WEBM')) {
  // WebM格式的特征
  mimeType = 'video/webm';
} else if (headerStr.startsWith('GIF')) {
  // GIF格式的特征
  mimeType = 'image/gif';
}

console.log('检测到的视频格式:', mimeType, '数据大小:', formatBytes(buffer.byteLength));
```

#### 格式特征识别
- **MP4**: 以 `ftyp` 开头
- **WebM**: 以 `RIFF` 开头且包含 `WEBM`
- **GIF**: 以 `GIF` 开头

### 4. **状态监控增强**

#### 新增状态显示
- **检测到的视频格式**: 实时显示当前检测到的视频格式
- **格式变化追踪**: 监控格式变化过程
- **调试信息**: 详细的格式检测日志

## 兼容性改进

### 1. **浏览器兼容性**
- **Chrome**: 支持所有格式，优先使用VP8/VP9
- **Firefox**: 支持WebM格式，VP8兼容性最好
- **Safari**: 支持H.264，WebM支持有限
- **Edge**: 现代版本支持所有格式

### 2. **编码器兼容性**
- **VP8**: 最广泛支持的WebM视频编码
- **VP9**: 高质量但兼容性稍差
- **H.264**: 最广泛支持的视频编码标准
- **Opus**: 现代音频编码，兼容性好

### 3. **容器格式兼容性**
- **WebM**: 开源容器格式，兼容性好
- **MP4**: 最广泛支持的容器格式

## 使用说明

### 1. **推流配置**
```typescript
// 推流器会自动选择最佳兼容格式
const streamer = new ImprovedRealtimeRTMPStreamer(roomId, pushUrl, streamKey);

// 可以查询实际使用的格式
const format = streamer.getRecordingFormat();
const mimeType = streamer.getRecordingMimeType();
```

### 2. **播放配置**
```typescript
// 播放端会自动检测格式并创建正确的Blob
const blob = new Blob([buffer], { type: detectedMimeType });
const videoUrl = URL.createObjectURL(blob);
```

### 3. **格式监控**
- 在状态面板中查看检测到的视频格式
- 监控格式变化过程
- 查看详细的调试日志

## 测试建议

### 1. **兼容性测试**
- 测试不同浏览器的格式支持
- 验证格式自动选择功能
- 测试格式回退机制

### 2. **播放测试**
- 测试不同格式视频的播放
- 验证自动格式检测功能
- 测试错误处理和恢复

### 3. **性能测试**
- 监控格式检测的性能影响
- 测试不同编码器的性能差异
- 验证内存使用情况

## 总结

通过这次更新，`improvedRealtimeRTMPStreamer.ts` 现在具备：

1. **智能格式选择**: 自动选择最兼容的录制格式
2. **动态格式检测**: 播放端自动识别视频格式
3. **兼容性优化**: 优先使用VP8等兼容性好的编码器
4. **状态监控**: 实时显示检测到的视频格式
5. **错误处理**: 完善的格式兼容性错误处理

这些更新确保了推流器能够在各种浏览器环境下正常工作，录制的视频流能够被正确播放，解决了之前的格式兼容性问题。
