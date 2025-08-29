# RTMP推流完整测试流程

## 🎯 测试目标

验证整个RTMP推流系统是否正常工作，包括：
1. Go推流脚本功能
2. RTMP服务器接收能力
3. 推流和接收的端到端连通性

## 📋 测试环境准备

### 1. 检查服务状态
```bash
# 检查直播服务是否运行
curl http://localhost:8098/health

# 检查端口监听状态
lsof -i :8098
lsof -i :1935  # RTMP端口
```

### 2. 确认FFmpeg安装
```bash
# 检查FFmpeg版本
ffmpeg -version

# 检查ffprobe是否可用
ffprobe -version
```

## 🚀 测试步骤

### 步骤1: 启动推流端

在一个终端窗口中运行推流脚本：

```bash
# 编译并运行推流脚本
go run rtmp-push-test.go
```

**预期输出**:
```
🚀 RTMP推流测试脚本
==================
📡 推流地址: rtmp://localhost:1935/live/test_stream_001
🎬 视频质量: 1280x720 (libx264, 30 fps, 2000 kbps)
⏱️  推流时长: 30 秒

🎬 开始推流到: rtmp://localhost:1935/live/test_stream_001
📊 视频参数: 1280x720, 30 fps, 2000 kbps

🔧 FFmpeg命令:
ffmpeg -f lavfi -i testsrc=size=1280x720:rate=30:duration=30 ...

📹 开始推流...
⏳ 请等待推流完成...

📊 推流进度: 100.0% (30/30秒)
✅ 推流测试完成！
```

### 步骤2: 启动接收端

在另一个终端窗口中运行接收测试：

```bash
# 运行接收测试脚本
./test-rtmp-receive.sh
```

**预期输出**:
```
🧪 RTMP推流接收测试
==================
📡 推流地址: rtmp://localhost:1935/live/test_stream_001
📁 输出文件: received_stream_20250828_140000.flv
⏱️  接收时长: 10 秒

🎬 开始接收RTMP流...
📹 请确保推流端正在运行

✅ 推流接收成功！
📁 文件已保存: received_stream_20250828_140000.flv

📊 文件信息:
-rw-r--r--  1 user  staff   2.3M Aug 28 14:00 received_stream_20250828_140000.flv

🎬 视频信息:
分辨率: 1280x720, 码率: 2000000bps, 帧率: 30/1
```

## 🔍 测试验证点

### 1. 推流端验证
- ✅ 脚本成功启动
- ✅ FFmpeg命令正确构建
- ✅ 推流进度正常显示
- ✅ 推流完成无错误

### 2. 接收端验证
- ✅ 成功连接到RTMP流
- ✅ 接收到视频数据
- ✅ 文件正确保存
- ✅ 视频信息完整

### 3. 数据完整性验证
- ✅ 文件大小合理（约2-3MB/10秒）
- ✅ 视频分辨率正确（1280x720）
- ✅ 码率符合预期（2000kbps）
- ✅ 帧率正常（30fps）

## 🛠️ 故障排除

### 常见问题及解决方案

#### 问题1: 推流端启动失败
**症状**: 脚本启动后立即退出
**可能原因**: FFmpeg未安装
**解决方案**:
```bash
# macOS
brew install ffmpeg

# Ubuntu
sudo apt install ffmpeg
```

#### 问题2: 推流连接失败
**症状**: FFmpeg显示连接错误
**可能原因**: RTMP服务器未运行
**解决方案**:
```bash
# 检查RTMP服务器状态
ps aux | grep srs
netstat -an | grep 1935

# 启动SRS服务器（如果使用SRS）
./scripts/start-srs.sh
```

#### 问题3: 接收端无法连接
**症状**: 接收脚本显示连接超时
**可能原因**: 推流端未启动或流密钥不匹配
**解决方案**:
1. 确认推流端正在运行
2. 检查流密钥是否一致
3. 验证推流地址格式

#### 问题4: 视频质量异常
**症状**: 接收的文件分辨率或码率不正确
**可能原因**: FFmpeg参数配置错误
**解决方案**:
1. 检查推流脚本中的质量配置
2. 确认编码参数设置
3. 查看FFmpeg输出日志

## 📊 性能测试

### 1. 长时间推流测试
```bash
# 修改推流时长为5分钟
# 编辑 rtmp-push-test.go 中的 Duration 字段
Duration: 300,  # 5分钟
```

### 2. 高码率测试
```bash
# 修改视频质量为1080p
# 编辑 rtmp-push-test.go 中的 Quality 字段
Quality: "1080p",  # 4Mbps, 30fps
```

### 3. 并发推流测试
```bash
# 在多个终端同时运行推流脚本
# 使用不同的流密钥
go run rtmp-push-test.go  # 默认 test_stream_001
# 修改脚本中的 StreamKey 后再次运行
```

## 🔄 自动化测试

### 创建测试脚本
```bash
#!/bin/bash
# test-rtmp-full.sh

echo "🧪 开始完整RTMP测试流程..."

# 后台启动推流
echo "📹 启动推流端..."
go run rtmp-push-test.go &
PUSH_PID=$!

# 等待推流启动
sleep 5

# 启动接收测试
echo "📺 启动接收端..."
./test-rtmp-receive.sh

# 等待推流完成
wait $PUSH_PID

echo "✅ 完整测试流程完成！"
```

### 运行自动化测试
```bash
chmod +x test-rtmp-full.sh
./test-rtmp-full.sh
```

## 📈 测试报告模板

### 测试结果记录
```
测试时间: 2025-08-28 14:00:00
测试环境: macOS 14.4.0, Go 1.23.0, FFmpeg 6.1

推流端测试:
- 启动状态: ✅ 成功
- 推流时长: 30秒
- 视频质量: 720p (1280x720, 2000kbps, 30fps)
- 错误数量: 0

接收端测试:
- 连接状态: ✅ 成功
- 接收时长: 10秒
- 文件大小: 2.3MB
- 视频信息: 1280x720, 2000kbps, 30fps

总体结果: ✅ 通过
```

## 🎯 下一步测试

### 1. 集成测试
- 测试与直播服务的集成
- 验证WebSocket推流功能
- 测试多用户并发推流

### 2. 压力测试
- 长时间推流稳定性
- 高并发推流性能
- 网络异常恢复能力

### 3. 功能扩展
- 支持更多视频格式
- 添加音频处理功能
- 实现推流录制功能

---

**测试脚本版本**: v1.0.0  
**最后更新**: 2025-08-28  
**测试状态**: 待执行
