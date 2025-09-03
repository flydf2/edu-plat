# 🎬 直播服务配置和部署指南

## 📋 概述

本指南将帮助您完成SRS流媒体服务器和直播服务的完整配置和部署。

## 🔧 环境准备

### 系统要求
- Docker 20.0+
- Go 1.23+
- MySQL 8.0+
- Redis 6.0+

### 端口规划
| 服务 | 端口 | 用途 |
|------|------|------|
| SRS RTMP | 1935 | RTMP推流接收 |
| SRS HTTP | 7080 | HLS播放服务 |
| SRS API | 1985 | 管理API |
| SRS WebRTC | 8000 | WebRTC推流 |
| 直播服务 | 8098 | REST API |

### 📋 端口分配

- **1935**: RTMP推流端口
- **7080**: HLS播放端口 
- **1985**: SRS管理API端口
- **8098**: 直播服务API端口

### 🔗 关键URL

- **推流地址**: `rtmp://localhost:1935/live/{streamKey}`
- **播放地址**: `http://localhost:7080/live/{roomId}/index.m3u8`
- **管理后台**: `http://localhost:7080`
- **API接口**: `http://localhost:8098/api/v1/live`

## 🚀 快速部署

### 1. 启动SRS流媒体服务器

```bash
# 进入直播服务目录
cd services/live-service

# 启动SRS服务器
./scripts/start-srs.sh
```

### 2. 启动直播服务

```bash
# 安装Go依赖
go mod tidy

# 启动直播服务
go run cmd/http/main.go
```

### 3. 验证服务状态

```bash
# 检查SRS状态
curl http://localhost:1985/api/v1/summaries

# 检查直播服务状态
curl http://localhost:8098/health
```

## 📁 配置文件详解

### SRS配置 (`configs/srs.conf`)

```conf
# 基础配置
listen              1935;           # RTMP监听端口
max_connections     1000;           # 最大连接数

# HTTP服务（HLS播放）
http_server {
    enabled         on;
    listen          7080;            # HTTP端口
    dir             ./objs/nginx/html;
    crossdomain     on;              # 允许跨域
}

# 管理API
http_api {
    enabled         on;
    listen          1985;            # API端口
    crossdomain     on;
}

# HLS配置
vhost __defaultVhost__ {
    hls {
        enabled         on;
        hls_path        ./objs/nginx/html;
        hls_fragment    10;          # 片段时长
        hls_window      60;          # 窗口大小
    }
    
    # 推流认证
    publish {
        auth_required   on;
        auth_url        http://localhost:8098/api/v1/live/auth/publish;
    }
    
    # 回调配置
    http_hooks {
        enabled         on;
        on_publish      http://localhost:8098/api/v1/live/publish/callback/on_publish;
        on_unpublish    http://localhost:8098/api/v1/live/publish/callback/on_unpublish;
    }
}
```

### 直播服务配置 (`configs/config.yaml`)

```yaml
server:
  port: 8098
  mode: debug

# 流媒体服务器配置
live_stream:
  rtmp_port: 1935
  hls_server_url: http://localhost:7080
  rtmp_server_url: rtmp://localhost:1935/live
  flv_server_url: http://localhost:7080
  max_duration: 14400
  segment_duration: 10
  max_viewers: 10000

# 数据库配置
database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: 12345678
    database: live_service
```

## 🔄 推流和播放流程

### 推流流程

1. **前端获取推流信息**
   ```bash
   GET /api/v1/live/publish/{roomId}/info
   ```

2. **开始推流**
   ```bash
   POST /api/v1/live/publish/{roomId}/start
   ```

3. **SRS认证回调**
   - SRS调用: `POST /api/v1/live/auth/publish`
   - 验证streamKey有效性
   - 返回认证结果

4. **推流地址格式**
   ```
   rtmp://localhost:1935/live/{streamKey}
   ```

### 播放流程

1. **获取播放地址**
   ```bash
   GET /api/v1/live/stream/{roomId}/urls
   ```

2. **播放地址格式**
   ```
   HLS: http://localhost:7080/live/{roomId}/index.m3u8
   FLV: http://localhost:7080/live/{roomId}.flv
   ```

## 🛠️ 运维操作

### 启动服务

```bash
# 启动SRS
./scripts/start-srs.sh

# 启动直播服务
go run cmd/http/main.go
```

### 停止服务

```bash
# 停止SRS
./scripts/stop-srs.sh

# 停止直播服务 (Ctrl+C)
```

### 查看日志

```bash
# SRS日志
docker logs -f srs-server

# 直播服务日志
# 日志输出到控制台
```

### 健康检查

```bash
# SRS健康检查
curl http://localhost:1985/api/v1/summaries

# 直播服务健康检查
curl http://localhost:8098/health

# 检查推流状态
curl http://localhost:8098/api/v1/live/stream/{roomId}/status
```

## 🔍 故障排除

### 常见问题

1. **SRS启动失败**
   - 检查端口是否被占用: `lsof -i :1935,8080,1985`
   - 检查Docker是否运行: `docker info`
   - 查看错误日志: `docker logs srs-server`

2. **推流认证失败**
   - 检查streamKey是否有效
   - 验证直播服务是否运行在8098端口
   - 检查数据库连接

3. **播放失败**
   - 确认房间状态为"live"
   - 检查HLS文件是否生成
   - 验证播放地址可访问性

4. **回调失败**
   - 检查网络连通性
   - 验证回调URL配置
   - 查看直播服务日志

### 调试命令

```bash
# 检查端口占用
netstat -tlnp | grep 1935
netstat -tlnp | grep 8080
netstat -tlnp | grep 8098

# 测试推流认证
curl -X POST http://localhost:8098/api/v1/live/auth/publish \
  -d "stream=test_stream_key"

# 测试推流地址
ffmpeg -re -i test.mp4 -c copy -f flv rtmp://localhost:1935/live/test_stream

# 测试播放地址
curl -I http://localhost:7080/live/test_room/index.m3u8
```

## 📊 监控指标

### SRS监控

```bash
# 获取服务器信息
curl http://localhost:1985/api/v1/summaries

# 获取流信息
curl http://localhost:1985/api/v1/streams

# 获取客户端信息
curl http://localhost:1985/api/v1/clients
```

### 直播服务监控

```bash
# 健康状态
curl http://localhost:8098/health

# 流状态
curl http://localhost:8098/api/v1/live/stream/{roomId}/status

# 房间统计
curl http://localhost:8098/api/v1/live/rooms/{roomId}/stats
```

## 🔒 安全配置

### 推流安全

1. **Token认证**: 在SRS配置中启用推流认证
2. **IP白名单**: 限制推流来源IP
3. **时间限制**: 设置推流时间限制

### 播放安全

1. **Referrer限制**: 限制播放页面来源
2. **Token验证**: 对重要内容启用播放认证
3. **防盗链**: 配置防盗链策略

## 📈 性能优化

### SRS优化

```conf
# 性能优化配置
tcp_nodelay     on;
min_latency     on;
max_connections 2000;

# 缓存优化
gop_cache       on;
queue_length    10;
```

### 系统优化

```bash
# 增加文件描述符限制
ulimit -n 65535

# 优化网络参数
echo 'net.core.rmem_max = 268435456' >> /etc/sysctl.conf
echo 'net.core.wmem_max = 268435456' >> /etc/sysctl.conf
sysctl -p
```

## 📝 部署检查清单

- [ ] Docker已安装并运行
- [ ] MySQL数据库已创建
- [ ] Redis服务已启动
- [ ] 端口1935、8080、1985、8098未被占用
- [ ] SRS配置文件已正确配置
- [ ] 直播服务配置文件已正确配置
- [ ] 数据库表已创建
- [ ] 网络连通性正常
- [ ] 防火墙规则已配置
- [ ] 监控和日志系统已配置

---

**配置完成后，您的直播平台就可以正常运行了！** 🎉