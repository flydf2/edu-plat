#!/bin/bash
set -e

# 服务列表
services=("aiagent-tools" "aiagnt-service" "etinstitu-service" "live-service" "trace-service")

# 远程服务器信息
REMOTE_USER="root"
REMOTE_HOST="123.56.22.187"
REMOTE_DIR="/www/wwwroot/edu.eluup.com/configs"

# 为每个服务创建启动脚本
for service in "${services[@]}"; do
    echo "创建 $service 启动脚本..."
    
    # 创建启动脚本
    echo '#!/bin/bash

# 启动脚本

# 服务目录
SERVICE_DIR='$REMOTE_DIR'/'$service'

# 二进制文件路径
BINARY_FILE="$SERVICE_DIR/'$service'-http"

# 检查二进制文件是否存在
if [ ! -f "$BINARY_FILE" ]; then
    echo "错误：二进制文件 $BINARY_FILE 不存在"
    exit 1
fi

# 启动服务
echo "启动 '$service'..."
cd "$SERVICE_DIR"
chmod +x "$BINARY_FILE"

# 后台运行服务
nohup "$BINARY_FILE" > "$SERVICE_DIR/'$service'.log" 2>&1 &

# 记录进程ID
echo $! > "$SERVICE_DIR/'$service'.pid"

echo "'$service' 已启动，进程ID: $(cat "$SERVICE_DIR/'$service'.pid")"
' > start.sh
    
    # 创建停止脚本
    echo '#!/bin/bash

# 停止脚本

# 服务目录
SERVICE_DIR='$REMOTE_DIR'/'$service'

# PID文件路径
PID_FILE="$SERVICE_DIR/'$service'.pid"

# 检查PID文件是否存在
if [ ! -f "$PID_FILE" ]; then
    echo "错误：PID文件 $PID_FILE 不存在"
    exit 1
fi

# 获取进程ID
PID=$(cat "$PID_FILE")

# 检查进程是否存在
if ps -p $PID > /dev/null; then
    echo "停止 '$service' (进程ID: $PID)..."
    kill $PID
    # 等待进程退出
    sleep 2
    
    # 检查进程是否仍然存在
    if ps -p $PID > /dev/null; then
        echo "强制停止 '$service'..."
        kill -9 $PID
    fi
    
    echo "'$service' 已停止"
else
    echo "'$service' 未运行"
fi

# 删除PID文件
rm -f "$PID_FILE"
' > stop.sh
    
    # 上传脚本到远程服务器
    scp start.sh "$REMOTE_USER@$REMOTE_HOST:$REMOTE_DIR/$service/start.sh"
    scp stop.sh "$REMOTE_USER@$REMOTE_HOST:$REMOTE_DIR/$service/stop.sh"
    
    # 设置执行权限
    ssh "$REMOTE_USER@$REMOTE_HOST" "chmod +x $REMOTE_DIR/$service/start.sh $REMOTE_DIR/$service/stop.sh"
    
    # 清理临时文件
    rm -f start.sh stop.sh
    
    echo "$service 脚本创建完成"
done

echo "所有服务脚本创建完成！"
