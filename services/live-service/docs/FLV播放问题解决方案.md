# FLV播放问题解决方案

## 问题描述
在播放FLV录制文件时遇到"播放错误，请检查文件是否存在"的问题，但HLS流播放正常。

## 问题分析

### 1. 文件状态检查
- ✅ 录制文件确实存在：`test_record_stream_5.1756947731885.flv` (751KB)
- ✅ HTTP访问正常：`curl -I` 返回 200 OK
- ✅ Content-Type正确：`video/x-flv`
- ❌ 浏览器原生播放失败

### 2. 根本原因
现代浏览器（Chrome、Firefox、Safari）**不支持原生FLV格式播放**。FLV是Adobe Flash的专有格式，随着Flash的淘汰，浏览器也移除了对FLV的原生支持。

## 解决方案

### 1. 使用flv.js库
添加flv.js支持，这是目前最流行的FLV播放解决方案：

```html
<script src="https://cdn.jsdelivr.net/npm/flv.js@latest"></script>
```

### 2. 更新播放器代码
```javascript
if (flvjs.isSupported()) {
    flvPlayer = flvjs.createPlayer({
        type: 'flv',
        url: url,
        isLive: false,
        hasAudio: true,
        hasVideo: true,
        enableWorker: true,
        enableStashBuffer: false,
        stashInitialSize: 128
    });
    
    flvPlayer.attachMediaElement(videoPlayer);
    flvPlayer.load();
}
```

### 3. 创建专用测试页面
创建了 `flv-test.html` 专门用于测试FLV播放功能。

## 测试方法

### 方法1：使用FLV测试页面（推荐）
1. 打开 `flv-test.html` 页面
2. 点击不同的测试按钮
3. 查看播放状态和错误信息

### 方法2：使用更新的简单播放器
1. 打开 `simple-player.html` 页面
2. 现在支持flv.js播放FLV文件

### 方法3：使用VLC播放器
直接在VLC中打开FLV文件URL：
```
http://localhost:9000/record/live/test_record_stream_5.1756947731885.flv
```

## 文件说明

### 可用的录制文件
- `test_record_stream_5.1756947731885.flv` - 751KB (推荐测试)
- `test_record_stream_5.1756947733307.flv` - 614KB
- `test_record_stream_5.1756947734430.flv` - 504B (可能不完整)
- `test_record_stream_5.1756949210220.flv` - 421KB (最新)

### 播放器文件
- `flv-test.html` - FLV专用测试页面
- `simple-player.html` - 更新的简单播放器（支持FLV和HLS）
- `hls-player.html` - HLS专用播放器

## 技术细节

### flv.js配置参数
- `type: 'flv'` - 指定文件类型
- `isLive: false` - 非直播流
- `hasAudio: true` - 包含音频
- `hasVideo: true` - 包含视频
- `enableWorker: true` - 启用Web Worker
- `enableStashBuffer: false` - 禁用缓存
- `stashInitialSize: 128` - 初始缓存大小

### 错误处理
```javascript
flvPlayer.on(flvjs.Events.ERROR, function(errorType, errorDetail, errorInfo) {
    console.error('FLV播放错误:', errorType, errorDetail, errorInfo);
    showStatus(`FLV播放错误: ${errorType} - ${errorDetail}`, 'error');
});
```

## 推荐使用方案

1. **开发测试**：使用 `flv-test.html` 进行FLV播放测试
2. **生产环境**：使用 `simple-player.html` 作为通用播放器
3. **HLS播放**：使用 `hls-player.html` 进行HLS流播放
4. **外部播放**：使用VLC等专业播放器

## 注意事项

1. flv.js需要现代浏览器支持（IE11+）
2. 某些FLV文件可能编码不完整，导致播放失败
3. 建议优先使用HLS格式进行网页播放
4. FLV文件主要用于录制和存储，HLS用于实时播放

## 配置时间
2024年9月4日
