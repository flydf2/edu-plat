#!/bin/bash

# 端口配置验证脚本

echo "🔍 验证端口配置更新..."

# 检查端口占用情况
echo "📊 当前端口占用情况："
echo "   1935端口 (RTMP):" 
lsof -i :1935 2>/dev/null || echo "   - 未占用"

echo "   7080端口 (HLS):"
lsof -i :7080 2>/dev/null || echo "   - 未占用"

echo "   8080端口 (原HLS):"
lsof -i :8080 2>/dev/null || echo "   - 未占用"

echo "   1985端口 (SRS API):"
lsof -i :1985 2>/dev/null || echo "   - 未占用"

echo "   8098端口 (直播服务):"
lsof -i :8098 2>/dev/null || echo "   - 未占用"

echo "   8000端口 (WebRTC):"
lsof -i :8000 2>/dev/null || echo "   - 未占用"

echo "   3478端口 (STUN):"
lsof -i :3478 2>/dev/null || echo "   - 未占用"

echo ""
echo "✅ 端口配置检查完成"

# 检查配置文件更新
echo ""
echo "📋 检查配置文件更新："

echo "   SRS配置文件 (configs/srs.conf):"
if grep -q "listen.*7080" configs/srs.conf 2>/dev/null; then
    echo "   ✅ HTTP端口已更新为7080"
else
    echo "   ❌ HTTP端口未正确更新"
fi

echo "   直播服务配置 (configs/config.yaml):"
if grep -q "hls_server_url.*7080" configs/config.yaml 2>/dev/null; then
    echo "   ✅ HLS服务器URL已更新为7080"
else
    echo "   ❌ HLS服务器URL未正确更新"
fi

if grep -q "flv_server_url.*7080" configs/config.yaml 2>/dev/null; then
    echo "   ✅ FLV服务器URL已更新为7080"
else
    echo "   ❌ FLV服务器URL未正确更新"
fi

echo "   启动脚本 (scripts/start-srs.sh):"
if grep -q "\-p 7080:7080" scripts/start-srs.sh 2>/dev/null; then
    echo "   ✅ Docker端口映射已更新为7080"
else
    echo "   ❌ Docker端口映射未正确更新"
fi

echo ""
echo "🎯 配置文件检查完成！"
echo ""
echo "📝 更新摘要："
echo "   - RTMP推流端口: 1935 (无变化)"
echo "   - HLS播放端口: 8080 → 7080 ✅"  
echo "   - SRS管理端口: 1985 (无变化)"
echo "   - 直播服务端口: 8098 (无变化)"
echo ""
echo "🚀 现在可以重新启动服务使用新端口配置！"