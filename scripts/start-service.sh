#!/bin/bash

# 用法: ./start-service.sh <service_name> <service_type> [--daemon]

# 检查参数
if [ $# -lt 2 ]; then
    echo "用法: $0 <service_name> <service_type> [--daemon]"
    echo "  service_name: 服务名称，如 auth-service"
    echo "  service_type: http 或 grpc"
    echo "  --daemon: 可选，以守护进程方式运行"
    exit 1
fi

SERVICE_NAME=$1
SERVICE_TYPE=$2
DAEMON=$3

# 加载环境变量
source $(dirname $0)/env.sh

# 设置服务路径
base_dir="$(cd $(dirname $0)/.. && pwd)"
bin_dir="$base_dir/configs"
config_dir="$base_dir/configs/$SERVICE_NAME/configs"
log_dir="$base_dir/logs"

# 确保日志目录存在
mkdir -p $log_dir
cd $bin_dir/${SERVICE_NAME}
# 构建命令 - 使用服务名称前缀
cmd="$bin_dir/${SERVICE_NAME}/${SERVICE_NAME}-${SERVICE_TYPE}"
log_file="$log_dir/${SERVICE_NAME}-${SERVICE_TYPE}.log"
error_log_file="$log_dir/${SERVICE_NAME}-${SERVICE_TYPE}-error.log"

# 设置配置文件路径
export CONFIG_PATH="$config_dir/config.yaml"

# 检查二进制文件是否存在
if [ ! -f $cmd ]; then
    echo "错误: 二进制文件 $cmd 不存在"
    exit 1
fi

# 检查配置文件是否存在
if [ ! -f $CONFIG_PATH ]; then
    echo "错误: 配置文件 $CONFIG_PATH 不存在"
    exit 1
fi

# 启动服务
start_service() {
    echo "启动 $SERVICE_NAME 的 $SERVICE_TYPE 服务..."
    echo "日志文件: $log_file"
    echo "错误日志: $error_log_file"
    echo "配置文件: $CONFIG_PATH"
    
    # 检查服务是否已经在运行
    if pgrep -f "$cmd" > /dev/null; then
        echo "警告: $SERVICE_NAME 的 $SERVICE_TYPE 服务已经在运行中"
        # 询问是否重启服务
        read -p "是否重启服务? (y/n): " answer
        if [ "$answer" != "y" ] && [ "$answer" != "Y" ]; then
            echo "取消启动"
            exit 0
        fi
        # 停止正在运行的服务
        pkill -f "$cmd"
        sleep 2
    fi
    
    if [ "$DAEMON" = "--daemon" ]; then
        # 以守护进程方式运行
        # 对于auth-service，由于它内部使用相对路径加载配置，所以需要特殊处理
        if [ "$SERVICE_NAME" = "auth-service" ]; then
            nohup $cmd > $log_file 2> $error_log_file &
        else
            nohup $cmd --config $CONFIG_PATH > $log_file 2> $error_log_file &
        fi
        echo "服务已在后台启动，进程ID: $!"
    else
        # 前台运行
        if [ "$SERVICE_NAME" = "auth-service" ]; then
            $cmd
        else
            $cmd --config $CONFIG_PATH
        fi
    fi
}

# 执行启动
start_service