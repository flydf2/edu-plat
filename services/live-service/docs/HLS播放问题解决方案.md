# HLS播放问题解决方案

## 问题描述
在播放HLS文件时遇到 `bufferAddCodecError` 错误，导致无法正常播放。

## 问题分析

### 1. m3u8文件格式问题
原始的m3u8文件内容不正确：
```
#EXTM3U
#EXT-X-STREAM-INF:BANDWIDTH=1,AVERAGE-BANDWIDTH=1
/live/live/test_record_stream_5.m3u8?hls_ctx=8o7afzg9%
```

这个文件指向了自己而不是实际的TS片段文件，这是SRS配置的问题。

### 2. SRS HLS配置问题
原始的HLS配置过于复杂，导致m3u8文件生成不正确。

## 解决方案

### 1. 简化SRS HLS配置
修改 `configs/custom_srs.conf` 中的HLS配置：

```conf
# HLS配置 - 简化配置
hls {
    enabled         on;
    hls_path        ./objs/nginx/html/live;
    hls_fragment    10;
    hls_window      60;
    hls_on_error    ignore;
    hls_storage     disk;
    hls_mount       [app]/[stream].m3u8;
    hls_cleanup     on;
    hls_dispose     30;
    hls_wait_keyframe on;
}
```

### 2. 改进HLS播放器
更新 `hls-player.html`，添加更好的错误处理：

```javascript
hls = new Hls({
    debug: true,
    enableWorker: true,
    lowLatencyMode: true,
    backBufferLength: 90
});

hls.on(Hls.Events.ERROR, function(event, data) {
    console.error('HLS错误:', data);
    if (data.fatal) {
        switch(data.type) {
            case Hls.ErrorTypes.NETWORK_ERROR:
                showStatus('网络错误，请检查流地址', 'error');
                break;
            case Hls.ErrorTypes.MEDIA_ERROR:
                showStatus('媒体错误，尝试恢复...', 'info');
                hls.recoverMediaError();
                break;
            default:
                showStatus(`HLS播放错误: ${data.details}`, 'error');
                break;
        }
    }
});
```

### 3. 创建简单播放器
创建 `simple-player.html` 作为备选方案，支持：
- FLV录制文件播放
- HLS流播放
- 更好的错误处理

## 推荐播放方法

### 方法1：使用FLV录制文件（推荐）
录制文件播放更稳定，没有HLS的复杂性：
```
http://localhost:9000/record/live/test_record_stream_5.1756947731885.flv
```

### 方法2：使用简单播放器
打开 `simple-player.html` 页面，提供：
- 一键播放录制文件
- HLS流播放
- 自动错误处理

### 方法3：使用VLC播放器
直接在VLC中打开录制文件URL：
```
http://localhost:9000/record/live/test_record_stream_5.1756947731885.flv
```

## 测试步骤

1. **重启SRS服务器**：
   ```bash
   docker restart srs-server
   ```

2. **测试FLV播放**：
   - 打开 `simple-player.html`
   - 点击"播放录制文件1"按钮

3. **测试HLS播放**：
   - 先运行推流生成HLS文件
   - 点击"播放HLS流"按钮

## 文件说明

- `hls-player.html` - 完整的HLS播放器（已优化错误处理）
- `simple-player.html` - 简单播放器（推荐使用）
- `playback.html` - 原始FLV播放器

## 注意事项

1. FLV录制文件播放更稳定，推荐优先使用
2. HLS播放需要活跃的推流才能正常工作
3. 如果HLS播放失败，可以尝试使用FLV录制文件
4. 确保SRS服务器正在运行

## 配置时间
2024年9月4日
