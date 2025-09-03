#!/bin/bash

# SRS流媒体服务器启动脚本（自定义配置）

echo "🚀 正在启动SRS流媒体服务器（自定义配置）..."

# 检查Docker是否运行
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker未运行，请先启动Docker"
    exit 1
fi

# 创建必要的目录
mkdir -p ~/service-edt-plat/services/live-service/data/srs/html/live
mkdir -p ~/service-edt-plat/services/live-service/data/srs/html/record
mkdir -p ~/service-edt-plat/services/live-service/data/srs/logs

# 复制配置文件
echo "📋 复制配置文件..."
cp /System/Volumes/Data/webcode/service-edt-plat/services/live-service/configs/custom_srs.conf ~/custom_srs.conf

# 停止现有的SRS容器（如果存在）
echo "📦 检查现有SRS容器..."
if docker ps -a | grep -q "srs-server"; then
    echo "🛑 停止现有SRS容器..."
    docker stop srs-server 2>/dev/null
    docker rm srs-server 2>/dev/null
fi

# 启动SRS服务器，明确指定使用自定义配置文件
echo "🎬 启动SRS流媒体服务器..."
docker run -d \
    --name srs-server \
    --restart unless-stopped \
    -p 1935:1935 \
    -p 1985:1985 \
    -p 9000:9000 \
    -p 8000:8000/udp \
    -p 3478:3478/udp \
    -v ~/custom_srs.conf:/usr/local/srs/conf/srs.conf \
    ossrs/srs:4 ./objs/srs -c /usr/local/srs/conf/srs.conf

    # -v ~/service-edt-plat/services/live-service/data/srs/html:/usr/local/srs/objs/nginx/html \
    # -v ~/service-edt-plat/services/live-service/data/srs/logs:/usr/local/srs/objs/logs \
    # ossrs/srs:4 ./objs/srs -c /usr/local/srs/conf/srs.conf

# 检查启动状态
sleep 3
if docker ps | grep -q "srs-server"; then
    echo "✅ SRS流媒体服务器启动成功！"
    echo ""
    echo "📋 服务信息："
    echo "   RTMP推流端口: 1935"
    echo "   HLS播放端口: 9000"
    echo "   API管理端口: 1985"
    echo "   WebRTC端口: 8000"
    echo "   STUN端口: 3478"
    echo ""
    echo "🔗 访问地址："
    echo "   管理后台: http://localhost:9000"
    echo "   API接口: http://localhost:1985/api/v1"
    echo "   推流地址: rtmp://localhost:1935/live/{room_id}"
    echo "   播放地址: http://localhost:9000/live/{room_id}/index.m3u8"
    echo "   WebRTC地址: webrtc://localhost:8000/live/{room_id}"
    echo ""
    echo "📁 HLS文件目录: ~/service-edt-plat/services/live-service/data/srs/html/live/"
    echo "📊 查看日志: docker logs -f srs-server"
    echo "🛑 停止服务: docker stop srs-server"
else
    echo "❌ SRS服务器启动失败，请检查配置"
    docker logs srs-server
    exit 1
fi