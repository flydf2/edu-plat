#!/bin/bash

# 无卷挂载SRS测试脚本

echo "🚀 正在启动SRS流媒体服务器（测试模式）..."

# 检查Docker是否运行
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker未运行，请先启动Docker"
    exit 1
fi

# 停止现有的SRS容器（如果存在）
echo "📦 检查现有SRS容器..."
if docker ps -a | grep -q "srs-server"; then
    echo "🛑 停止现有SRS容器..."
    docker stop srs-server 2>/dev/null
    docker rm srs-server 2>/dev/null
fi

# 启动SRS服务器（不使用卷挂载）
echo "🎬 启动SRS流媒体服务器..."
docker run -d \
    --name srs-server \
    --restart unless-stopped \
    -p 1935:1935 \
    -p 1985:1985 \
    -p 7080:7080 \
    -p 8000:8000/udp \
    ossrs/srs:4

# 检查启动状态
sleep 5
if docker ps | grep -q "srs-server"; then
    echo "✅ SRS流媒体服务器启动成功！"
    echo ""
    echo "📋 服务信息："
    echo "   RTMP推流端口: 1935"
    echo "   HLS播放端口: 7080"
    echo "   API管理端口: 1985" 
    echo "   WebRTC端口: 8000"
    echo ""
    echo "🔗 访问地址："
    echo "   管理后台: http://localhost:7080"
    echo "   API接口: http://localhost:1985/api/v1"
    echo "   推流地址: rtmp://localhost:1935/live/{stream_key}"
    echo "   播放地址: http://localhost:7080/live/{stream_key}.m3u8"
    echo ""
    echo "📊 查看日志: docker logs -f srs-server"
    echo "🛑 停止服务: docker stop srs-server"
else
    echo "❌ SRS服务器启动失败，请检查配置"
    if docker logs srs-server 2>/dev/null; then
        docker logs srs-server
    else
        echo "无法获取容器日志"
    fi
    exit 1
fi