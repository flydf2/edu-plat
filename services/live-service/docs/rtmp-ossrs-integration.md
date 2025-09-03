# 推流接口向OSSRS推流集成配置

## 概述

本文档记录了推流接口向OSSRS（Simple Realtime Server）推流的完整配置，确保推流数据能正确转发到OSSRS服务器，并在映射目录中生成HLS文件。

## 修改内容

### 1. WebSocket处理器修改 (internal/handler/websocket_handler.go)

#### 主要变更
- 修改RTMP推流地址构建逻辑，使用房间ID作为流名称
- 优化FFmpeg命令参数，添加低延迟和性能优化选项
- 确保推流数据能正确转发到OSSRS服务器

#### 关键代码变更
```go
// 构建RTMP推流地址 - 使用房间ID作为流名称，确保HLS文件能正确生成
rtmpUrl := fmt.Sprintf("%s/%s", rtmpServerUrl, room.RoomID)

// 优化FFmpeg命令
cmd := exec.Command("ffmpeg",
    "-f", "mpegts", // 输入格式为MPEG-TS
    "-i", "pipe:0", // 从stdin读取输入
    "-c", "copy", // 直接复制音视频流，不重新编码
    "-f", "flv", // 输出格式为FLV
    "-flvflags", "no_duration_filesize", // 禁用FLV元数据写入
    "-tune", "zerolatency", // 优化低延迟
    "-preset", "ultrafast", // 使用最快的编码预设
    rtmpUrl) // RTMP推流地址
```

### 2. SRS配置文件优化 (configs/custom_srs.conf)

#### 主要变更
- 优化HLS配置，确保文件生成到正确的映射目录
- 禁用HLS加密，简化测试环境
- 配置HLS文件路径为 `./objs/nginx/html/live`

#### 关键配置
```conf
# HLS配置 - 优化HLS文件生成
hls {
    enabled         on;
    hls_path        ./objs/nginx/html/live;  # 确保HLS文件生成到live目录
    hls_fragment    10;          # HLS片段时长（秒）
    hls_window      60;          # HLS窗口大小
    hls_keys        off;         # 禁用加密，简化测试
}
```

### 3. SRS启动脚本优化 (scripts/start-srs-custom.sh)

#### 主要变更
- 创建必要的目录结构（live、record、logs）
- 优化目录映射配置
- 添加日志目录映射

#### 关键配置
```bash
# 创建必要的目录
mkdir -p ~/service-edt-plat/services/live-service/data/srs/html/live
mkdir -p ~/service-edt-plat/services/live-service/data/srs/html/record
mkdir -p ~/service-edt-plat/services/live-service/data/srs/logs

# 目录映射
-v ~/service-edt-plat/services/live-service/data/srs/html:/usr/local/srs/objs/nginx/html \
-v ~/service-edt-plat/services/live-service/data/srs/logs:/usr/local/srs/objs/logs \
```

## 推流流程

### 1. 推流地址格式
```
rtmp://localhost:1935/live/{room_id}
```

### 2. HLS播放地址格式
```
http://localhost:7080/live/{room_id}/index.m3u8
```

### 3. 文件映射关系
- 本地目录: `~/service-edt-plat/services/live-service/data/srs/html/live/{room_id}/`
- 容器内目录: `/usr/local/srs/objs/nginx/html/live/{room_id}/`
- 生成文件: `index.m3u8`, `*.ts` 片段文件

## 测试验证

### 1. 启动SRS服务器
```bash
bash scripts/start-srs-custom.sh
```

### 2. 运行完整测试
```bash
node test-rtmp-ossrs.js
```

### 3. 检查HLS文件
```bash
./check-hls-files.sh [stream_name]
```

### 4. 手动验证
```bash
# 检查映射目录
ls -la ~/service-edt-plat/services/live-service/data/srs/html/live/

# 检查特定流
ls -la ~/service-edt-plat/services/live-service/data/srs/html/live/test_stream_001/
```

## 服务端口

- **RTMP推流**: 1935
- **HLS播放**: 7080
- **API管理**: 1985
- **WebRTC**: 8000

## 访问地址

- **SRS管理后台**: http://localhost:7080
- **SRS API接口**: http://localhost:1985/api/v1
- **HLS播放**: http://localhost:7080/live/{room_id}/index.m3u8
- **FLV播放**: http://localhost:7080/live/{room_id}.flv

## 故障排除

### 1. HLS文件未生成
- 检查SRS服务器是否正常运行
- 验证目录映射是否正确
- 检查推流是否成功建立

### 2. 推流失败
- 检查FFmpeg是否安装
- 验证RTMP地址格式
- 查看SRS服务器日志

### 3. 播放失败
- 检查HLS文件是否生成
- 验证播放地址格式
- 检查网络连接

## 注意事项

1. **目录权限**: 确保映射目录有正确的读写权限
2. **FFmpeg依赖**: 系统需要安装FFmpeg
3. **端口冲突**: 确保相关端口未被其他服务占用
4. **存储空间**: 监控HLS文件占用空间，及时清理

## 总结

通过以上配置，推流接口现在能够：
- 正确接收WebSocket推流数据
- 使用FFmpeg转发到OSSRS服务器
- 在映射目录中生成HLS文件
- 支持多种播放格式（HLS、FLV、RTMP）

推流到OSSRS服务器的功能已经完全集成，可以在 `./data/srs/html/live/` 目录中看到生成的HLS文件。
