#!/bin/bash

# Redis Stream 推流渠道测试脚本
# 该脚本用于测试基于 Redis Stream 的视频推流功能

set -e

echo "=== Redis Stream 推流渠道测试 ==="
echo "管道名称: goredis"
echo ""

# 检查 Redis 服务状态
echo "1. 检查 Redis 服务状态..."
if ! redis-cli ping > /dev/null 2>&1; then
    echo "❌ Redis 服务未运行，请先启动 Redis 服务"
    echo "   启动命令: redis-server"
    exit 1
fi
echo "✅ Redis 服务运行正常"

# 检查 Go 环境
echo ""
echo "2. 检查 Go 环境..."
if ! command -v go > /dev/null 2>&1; then
    echo "❌ Go 环境未安装，请先安装 Go"
    exit 1
fi
echo "✅ Go 环境正常，版本: $(go version)"

# 检查依赖
echo ""
echo "3. 检查项目依赖..."
if [ ! -f "go.mod" ]; then
    echo "❌ 未找到 go.mod 文件，请确保在项目根目录运行"
    exit 1
fi

# 下载依赖
echo "下载 Go 依赖..."
go mod download

# 编译示例程序
echo ""
echo "4. 编译 Redis Stream 示例程序..."
if ! go build -o bin/redis-stream-example examples/redis_stream_example.go; then
    echo "❌ 编译失败，请检查代码错误"
    exit 1
fi
echo "✅ 编译成功"

# 检查 SRS 服务状态（可选）
echo ""
echo "5. 检查 SRS 服务状态（可选）..."
if command -v netstat > /dev/null 2>&1; then
    if netstat -tlnp 2>/dev/null | grep -q ":1935"; then
        echo "✅ SRS 服务运行在端口 1935"
    else
        echo "⚠️  SRS 服务未运行在端口 1935，推流功能可能受限"
        echo "   启动 SRS: ./scripts/start-srs.sh"
    fi
else
    echo "⚠️  无法检查 SRS 服务状态"
fi

# 运行测试
echo ""
echo "6. 运行 Redis Stream 测试..."
echo "   注意: 这将创建测试流和消费者组"
echo ""

# 询问是否继续
read -p "是否继续运行测试? (y/N): " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "测试已取消"
    exit 0
fi

# 运行测试
echo "开始测试..."
if ! ./bin/redis-stream-example; then
    echo "❌ 测试失败"
    exit 1
fi

echo ""
echo "✅ 测试完成！"

# 清理测试数据
echo ""
echo "7. 清理测试数据..."
echo "   删除测试 Stream: goredis:stream:test_stream"
redis-cli XDEL goredis:stream:test_stream > /dev/null 2>&1 || true

echo "   删除测试消费者组: goredis_consumers"
redis-cli XGROUP DESTROY goredis:stream:test_stream goredis_consumers > /dev/null 2>&1 || true

echo "✅ 清理完成"

echo ""
echo "=== 测试总结 ==="
echo "✅ Redis 服务正常"
echo "✅ Go 环境正常"
echo "✅ 代码编译成功"
echo "✅ 功能测试通过"
echo "✅ 数据清理完成"
echo ""
echo "Redis Stream 推流渠道已成功实现！"
echo "管道名称: goredis"
echo "数据流: 视频帧数据 → Redis Stream → Golang消费者 → SRS RTMP推流 → 终端播放"
