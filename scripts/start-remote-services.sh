#!/bin/bash

# 远程服务器信息
REMOTE_SERVER="root@123.56.22.187"
REMOTE_BASE_DIR="/www/wwwroot/edu.eluup.com/configs"

# 本地日志目录
LOCAL_LOG_DIR="/System/Volumes/Data/webcode/service-edt-plat/scripts/startlog"
mkdir -p "$LOCAL_LOG_DIR"

# 日志文件
LOG_FILE="$LOCAL_LOG_DIR/start-$(date +%Y%m%d%H%M%S).log"
echo "Starting remote services..." > "$LOG_FILE"
echo "Timestamp: $(date)" >> "$LOG_FILE"
echo "----------------------------------------" >> "$LOG_FILE"

# 服务列表
services=("aiagent-talent-spotter" "aiagent-tools" "aiagnt-service" "auth-service" "collect-service" "comment-service" "configs" "course-service" "etinstitu-service" "file-service" "gateway-service" "like-service" "live-service" "logs" "message-service" "news-service" "notice-service" "order-service" "payment-service" "relation-service" "reminder-service" "spider-service" "task-service" "trace-service" "user-service")

for service in "${services[@]}"; do
    echo "Processing service: $service" >> "$LOG_FILE"
    
    # 检查服务目录是否存在
    ssh "$REMOTE_SERVER" "ls -la "$REMOTE_BASE_DIR/$service"" >> "$LOG_FILE" 2>&1
    
    # 检查是否有可执行文件
    executable=$(ssh "$REMOTE_SERVER" "find "$REMOTE_BASE_DIR/$service" -name "*-http" -type f -executable | head -1")
    
    if [ -n "$executable" ]; then
        echo "Found executable: $executable" >> "$LOG_FILE"
        
        # 检查是否有启动脚本
        start_script="$REMOTE_BASE_DIR/$service/start.sh"
        if ssh "$REMOTE_SERVER" "[ -f "$start_script" ]"; then
            echo "Using existing start script: $start_script" >> "$LOG_FILE"
            ssh "$REMOTE_SERVER" "cd "$REMOTE_BASE_DIR/$service" && ./start.sh" >> "$LOG_FILE" 2>&1
        else
            echo "No start script found, starting executable directly" >> "$LOG_FILE"
            # 直接启动可执行文件（后台运行）
            ssh "$REMOTE_SERVER" "cd "$REMOTE_BASE_DIR/$service" && nohup "$executable" > ./service.log 2>&1 &"
            # 检查是否启动成功
            ssh "$REMOTE_SERVER" "ps aux | grep "$(basename $executable)" | grep -v grep" >> "$LOG_FILE" 2>&1
        fi
    else
        echo "No executable found for service: $service" >> "$LOG_FILE"
    fi
    
    echo "----------------------------------------" >> "$LOG_FILE"
done

echo "All services processed. Check log file for details: $LOG_FILE"
echo "All services processed. Check log file for details: $LOG_FILE"
