#!/bin/bash

# 推送测试数据到Redis Stream

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${GREEN}推送测试数据到Redis Stream${NC}"
echo "=============================="

# 配置
STREAM_KEY="goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511"
ROOM_ID="10_1e76d60919da9f2b41421ff38c9d1511"

echo -e "${BLUE}Stream Key:${NC} $STREAM_KEY"
echo -e "${BLUE}Room ID:${NC} $ROOM_ID"
echo ""

# 检查Redis连接
if ! redis-cli ping > /dev/null 2>&1; then
    echo -e "${RED}错误: Redis服务未运行${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Redis连接正常${NC}"

# 创建测试数据
create_test_frame() {
    local frame_id=$1
    local timestamp=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
    local data_size=$2
    local test_data=$(head -c $data_size /dev/urandom | base64)
    
    cat << EOF
{
  "frame_id": "frame_${frame_id}_$(date +%s)",
  "timestamp": "$timestamp",
  "data": "$test_data",
  "type": "video",
  "codec": "h264",
  "width": 1920,
  "height": 1080,
  "bitrate": 2000000
}
EOF
}

# 推送单条消息
push_single_message() {
    local frame_data=$(create_test_frame $1 1024)
    local result=$(redis-cli XADD $STREAM_KEY * frame_data "$frame_data")
    echo "推送消息ID: $result"
}

# 批量推送消息
push_batch_messages() {
    local count=$1
    local batch_size=$2
    
    echo "开始批量推送 $count 条消息，每批 $batch_size 条..."
    
    for ((i=1; i<=count; i+=batch_size)); do
        local current_batch=$((count - i + 1))
        if [ $current_batch -gt $batch_size ]; then
            current_batch=$batch_size
        fi
        
        echo "推送第 $i-$((i+current_batch-1)) 条消息..."
        
        for ((j=0; j<current_batch; j++)); do
            push_single_message $((i+j)) > /dev/null
        done
        
        # 显示进度
        local progress=$((i * 100 / count))
        printf "\r进度: %d%% (%d/%d)" $progress $i $count
    done
    
    echo ""
    echo -e "${GREEN}✓ 批量推送完成${NC}"
}

# 主菜单
show_menu() {
    echo ""
    echo "请选择操作："
    echo "1. 推送单条测试消息"
    echo "2. 推送10条测试消息"
    echo "3. 推送100条测试消息"
    echo "4. 推送1000条测试消息"
    echo "5. 自定义推送数量"
    echo "6. 查看当前Stream状态"
    echo "7. 清空Stream"
    echo "8. 退出"
    echo ""
    read -p "请输入选择 (1-8): " choice
}

# 查看Stream状态
show_stream_status() {
    echo ""
    echo -e "${BLUE}Stream状态:${NC}"
    local count=$(redis-cli XLEN $STREAM_KEY)
    echo "消息数量: $count"
    
    if [ "$count" -gt 0 ]; then
        echo ""
        echo -e "${BLUE}最新3条消息:${NC}"
        redis-cli XREVRANGE $STREAM_KEY + - COUNT 3
    fi
}

# 清空Stream
clear_stream() {
    echo ""
    read -p "确定要清空Stream吗？(y/N): " confirm
    if [[ $confirm =~ ^[Yy]$ ]]; then
        redis-cli DEL $STREAM_KEY
        echo -e "${GREEN}✓ Stream已清空${NC}"
    else
        echo "操作已取消"
    fi
}

# 主循环
while true; do
    show_menu
    
    case $choice in
        1)
            echo "推送单条测试消息..."
            push_single_message 1
            ;;
        2)
            push_batch_messages 10 5
            ;;
        3)
            push_batch_messages 100 10
            ;;
        4)
            push_batch_messages 1000 50
            ;;
        5)
            read -p "请输入要推送的消息数量: " custom_count
            if [[ $custom_count =~ ^[0-9]+$ ]] && [ $custom_count -gt 0 ]; then
                push_batch_messages $custom_count 10
            else
                echo -e "${RED}无效的数量${NC}"
            fi
            ;;
        6)
            show_stream_status
            ;;
        7)
            clear_stream
            ;;
        8)
            echo "退出"
            break
            ;;
        *)
            echo -e "${RED}无效选择${NC}"
            ;;
    esac
done

echo ""
echo -e "${GREEN}测试数据推送完成！${NC}"
echo ""
echo "现在可以运行消费测试："
echo "./scripts/quick_consume_test.sh"
