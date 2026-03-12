#!/bin/bash

# aiagent-tools 启动脚本

# 服务目录
SERVICE_DIR=REMOTE_DIR/aiagent-tools

# 二进制文件路径
BINARY_FILE=$SERVICE_DIR/aiagent-tools-http

# 检查二进制文件是否存在
if [ ! -f "$BINARY_FILE" ]; then
    echo "错误：二进制文件 $BINARY_FILE 不存在"
    exit 1
fi

# 启动服务
echo "启动 aiagent-tools..."
cd "$SERVICE_DIR"
chmod +x "$BINARY_FILE"

# 后台运行服务
nohup "$BINARY_FILE" > "$SERVICE_DIR/aiagent-tools.log" 2>&1 &

# 记录进程ID
echo $! > "$SERVICE_DIR/aiagent-tools.pid"

echo "aiagent-tools 已启动，进程ID: $(cat "$SERVICE_DIR/aiagent-tools.pid")"
