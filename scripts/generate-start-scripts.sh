#!/bin/bash
set -e

# 生成所有服务的启动脚本

# 服务列表
services=("auth-service" "user-service" "course-service" "file-service" "order-service" "payment-service" "message-service" "comment-service" "collect-service" "news-service" "notice-service" "task-service" "relation-service" "reminder-service" "gateway-service")

# 脚本目录
SCRIPT_DIR="$(cd $(dirname $0) && pwd)"

# 为每个服务生成启动和停止脚本
for service in "${services[@]}"; do
    # 检查服务目录是否存在
    if [ -d "$SCRIPT_DIR/../services/$service" ]; then
        # 确保bin目录存在
        mkdir -p "$SCRIPT_DIR/../bin/$service/configs"

        # 复制配置文件到 bin/configs 目录
        cp "$SCRIPT_DIR/../configs/$service/config.yaml" "$SCRIPT_DIR/../bin/$service/configs/"
        #移动bin目录
        cp "$SCRIPT_DIR/../services/$service/bin/$service-http" "$SCRIPT_DIR/../bin/$service"
        cp "$SCRIPT_DIR/../services/$service/bin/$service-grpc" "$SCRIPT_DIR/../bin/$service"

        echo "为 $service 生成启动脚本..."
        
        # 创建服务专用启动脚本
        service_start_script="$SCRIPT_DIR/start-$service.sh"
        
        # 对于auth-service添加特殊处理逻辑
        if [ "$service" = "auth-service" ]; then
            cat > $service_start_script << EOF
#!/bin/bash

# $service 专用启动脚本

# 加载环境变量
source /www/wwwroot/edu.eluup.com/scripts/env.sh

# 设置服务路径
base_dir="/www/wwwroot/edu.eluup.com"
bin_dir="\$base_dir/bin"
config_dir="\$base_dir/configs/$service"
log_dir="\$base_dir/logs"

# 确保日志目录存在
mkdir -p "\$log_dir"

# 确保配置目录存在
mkdir -p "\$config_dir"

# 特殊处理auth-service的配置文件
# auth-service使用相对路径加载配置，需要确保配置文件在正确位置
if [ ! -f "\$config_dir/config.yaml" ]; then
    # 如果统一配置目录中的配置不存在，尝试从服务目录复制
    SERVICE_CONFIG_DIR="\$base_dir/services/$service/configs"
    if [ -f "\$SERVICE_CONFIG_DIR/config.yaml" ]; then
        echo "复制配置文件到统一配置目录..."
        cp "\$SERVICE_CONFIG_DIR/config.yaml" "\$config_dir/"
    fi
fi

# 检查服务类型（HTTP或gRPC）
if [ -f "\$bin_dir/${service}-http" ]; then
    bash /www/wwwroot/edu.eluup.com/scripts/start-service.sh $service http --daemon
fi

if [ -f "\$bin_dir/${service}-grpc" ]; then
    bash /www/wwwroot/edu.eluup.com/scripts/start-service.sh $service grpc --daemon
fi

# 等待服务启动
sleep 2

# 检查服务状态
bash /www/wwwroot/edu.eluup.com/scripts/check-service.sh $service http

EOF
        else
            # 其他服务使用标准启动脚本
            cat > $service_start_script << EOF
#!/bin/bash

# $service 专用启动脚本

# 加载环境变量
source /www/wwwroot/edu.eluup.com/scripts/env.sh

# 设置服务路径
base_dir="/www/wwwroot/edu.eluup.com"

bin_dir="\$base_dir/bin"
config_dir="\$base_dir/configs/$service"
log_dir="\$base_dir/logs"

# 确保日志目录存在
mkdir -p "\$log_dir"

# 检查服务类型（HTTP或gRPC）
if [ -f "\$bin_dir/${service}-http" ]; then
    bash /www/wwwroot/edu.eluup.com/scripts/start-service.sh $service http --daemon
fi

if [ -f "\$bin_dir/${service}-grpc" ]; then
    bash /www/wwwroot/edu.eluup.com/scripts/start-service.sh $service grpc --daemon
fi

# 等待服务启动
sleep 2

# 检查服务状态
bash /www/wwwroot/edu.eluup.com/scripts/check-service.sh $service http

EOF
        fi
        
        # 设置脚本可执行权限
        chmod +x $service_start_script
        
        # 创建服务专用停止脚本
        service_stop_script="$SCRIPT_DIR/stop-$service.sh"
        cat > $service_stop_script << EOF
#!/bin/bash

# $service 专用停止脚本

bash /www/wwwroot/edu.eluup.com/scripts/stop-service.sh $service http
bash /www/wwwroot/edu.eluup.com/scripts/stop-service.sh $service grpc

EOF
        
        # 设置脚本可执行权限
        chmod +x $service_stop_script
        
    fi
done

# 设置所有脚本的可执行权限
chmod +x $SCRIPT_DIR/start-service.sh
chmod +x $SCRIPT_DIR/stop-service.sh
chmod +x $SCRIPT_DIR/check-service.sh
chmod +x $SCRIPT_DIR/start-all-services.sh
chmod +x $SCRIPT_DIR/stop-all-services.sh
chmod +x $SCRIPT_DIR/migrate-all.sh

# 生成部署说明文档
docs_dir="$SCRIPT_DIR/../docs"
cat > $docs_dir/deployment_guide.md << EOF
# 家教平台二进制部署说明

## 环境要求
- Linux 系统
- Go 1.21+（用于构建）
- MySQL 8.0+（数据库）
- Redis 6.0+（缓存）

## 部署步骤

### 1. 环境配置
修改 `/www/wwwroot/edu.eluup.com/scripts/env.sh` 文件，设置数据库连接、Redis连接等环境变量。

### 2. 构建二进制文件
运行以下命令构建所有服务的二进制文件：
```bash
cd /www/wwwroot/edu.eluup.com
bash scripts/build-all.sh
```

### 3. 配置文件修改
根据目标环境修改各服务的配置文件 `/www/wwwroot/edu.eluup.com/configs/<service_name>/config.yaml`。

### 4. 数据库迁移
运行以下命令执行所有服务的数据库迁移：
```bash
bash /www/wwwroot/edu.eluup.com/scripts/migrate-all.sh
```

### 5. 启动服务
运行以下命令启动所有服务：
```bash
bash /www/wwwroot/edu.eluup.com/scripts/start-all-services.sh
```

### 6. 服务状态检查
运行以下命令检查所有服务的运行状态：
```bash
bash /www/wwwroot/edu.eluup.com/scripts/start-all-services.sh status
```

### 7. 停止服务
运行以下命令停止所有服务：
```bash
bash /www/wwwroot/edu.eluup.com/scripts/stop-all-services.sh
```

## 日志管理
所有服务的日志文件存储在 `/www/wwwroot/edu.eluup.com/logs/` 目录下，可以使用以下命令查看特定服务的日志：
```bash
tail -f /www/wwwroot/edu.eluup.com/logs/<service_name>-<service_type>.log
```

## 部署策略
推荐使用蓝绿部署或滚动部署策略，确保服务的平滑更新和回滚能力。

## 监控与维护
建议集成 Prometheus 和 Grafana 进行服务监控，并定期备份数据库和重要数据。
EOF

echo "所有启动脚本生成完成！"
echo "请查看 $docs_dir/deployment_guide.md 获取详细的部署说明。"