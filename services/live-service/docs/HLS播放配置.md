# SRS HLS播放配置

## 概述
配置SRS流媒体服务器支持HLS（HTTP Live Streaming）播放功能。

## HLS配置说明

### 1. SRS配置文件
文件：`configs/custom_srs.conf`

HLS配置已在vhost中设置：
```conf
vhost __defaultVhost__ {
    # HLS配置 - 优化HLS文件生成
    hls {
        enabled         on;
        hls_path        ./objs/nginx/html/live;  # HLS文件生成目录
        hls_fragment    10;          # HLS片段时长（秒）
        hls_window      60;          # HLS窗口大小
        hls_on_error    ignore;      # 错误处理
        hls_storage     disk;        # 存储方式
        hls_mount       [vhost]/[app]/[stream].m3u8;
        hls_td_ratio    1.5;         # 时间偏移比例
        hls_aof_ratio   2.0;         # 音频偏移比例
        hls_acodec      aac;         # 音频编码
        hls_vcodec      h264;        # 视频编码
        hls_cleanup     on;          # 自动清理
        hls_dispose     30;          # 清理时间（秒）
        hls_wait_keyframe on;        # 等待关键帧
        hls_keys        off;         # 禁用加密，简化测试
        hls_fragments_per_key 5;     # 每个密钥的片段数
    }
}
```

## 生成HLS文件

### 方法1：使用测试脚本
运行测试脚本自动生成HLS文件：
```bash
./test-hls-generation.sh
```

### 方法2：手动推流
使用ffmpeg推流到SRS：
```bash
ffmpeg -re -i input.mp4 -c:v libx264 -preset fast -crf 23 -c:a aac -b:a 128k -f flv rtmp://localhost:1935/live/stream_name
```

## 播放HLS文件

### 1. 播放地址格式
```
http://localhost:9000/live/[app]/[stream].m3u8
```

### 2. 使用HLS播放器
- 打开 `hls-player.html` 页面
- 输入HLS播放地址
- 点击播放按钮

### 3. 直接URL访问
在支持HLS的播放器中直接打开m3u8文件URL

## 文件结构

HLS文件生成在Docker容器内的目录结构：
```
/usr/local/srs/objs/nginx/html/live/
└── live/                    # app名称
    └── stream_name.m3u8     # HLS播放列表文件
    └── stream_name-0.ts     # HLS片段文件
    └── stream_name-1.ts
    └── ...
```

## 测试步骤

1. **启动SRS服务器**：
   ```bash
   docker restart srs-server
   ```

2. **生成HLS文件**：
   ```bash
   ./test-hls-generation.sh
   ```

3. **检查HLS文件**：
   ```bash
   docker exec srs-server ls -la /usr/local/srs/objs/nginx/html/live/live/
   ```

4. **测试播放地址**：
   ```bash
   curl -I http://localhost:9000/live/live/test_record_stream_5.m3u8
   ```

5. **使用播放器**：
   - 打开 `hls-player.html`
   - 输入播放地址
   - 开始播放

## 常用命令

### 检查SRS状态
```bash
curl http://localhost:1985/api/v1/streams/
```

### 检查HLS文件
```bash
docker exec srs-server find /usr/local/srs/objs/nginx/html/live -name "*.m3u8" -type f
```

### 查看HLS目录
```bash
docker exec srs-server ls -la /usr/local/srs/objs/nginx/html/live/
```

## 注意事项

1. HLS文件只有在有活跃推流时才会生成
2. 推流停止后，HLS文件会根据配置自动清理
3. 确保推流格式支持HLS（H.264视频 + AAC音频）
4. HLS播放有延迟（通常10-30秒）

## 配置时间
2024年9月4日
