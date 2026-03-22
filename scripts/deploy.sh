#!/bin/bash
set -e

# 定义服务列表
services=()

# 远程服务器信息
REMOTE_USER="root"
REMOTE_HOST="123.56.22.187"
REMOTE_DIR="/www/wwwroot/edu.eluup.com/configs"

# 本地目录
LOCAL_DIR="/System/Volumes/Data/webcode/service-edt-plat"

# 版本号（使用时间戳）
VERSION=$(date '+%Y%m%d%H%M%S')

# 加载服务列表
load_services() {
    local specified_services=($@)
    
    echo "加载服务列表..."
    if [ ${#specified_services[@]} -gt 0 ]; then
        # 使用指定的服务列表
        services=(${specified_services[@]})
        echo "指定服务列表: ${services[*]}"
    else
        # 从services目录中读取所有服务目录
        services=($(ls -d services/*/ | sed 's/services\///;s/\///'))
        echo "服务列表: ${services[*]}"
    fi
}

# 备份远程二进制文件
backup_remote_binaries() {
    echo "备份远程二进制文件..."
    for service in "${services[@]}"; do
        echo "   备份 $service..."
        # 检查远程服务目录是否存在
        if ssh "$REMOTE_USER@$REMOTE_HOST" "test -d $REMOTE_DIR/$service"; then
            # 备份http二进制文件
            if ssh "$REMOTE_USER@$REMOTE_HOST" "test -f $REMOTE_DIR/$service/${service}-http"; then
                ssh "$REMOTE_USER@$REMOTE_HOST" "cp $REMOTE_DIR/$service/${service}-http $REMOTE_DIR/$service/${service}-http.bak.$VERSION"
                echo "       已备份 ${service}-http 到 ${service}-http.bak.$VERSION"
            fi
            # 备份grpc二进制文件
            if ssh "$REMOTE_USER@$REMOTE_HOST" "test -f $REMOTE_DIR/$service/${service}-grpc"; then
                ssh "$REMOTE_USER@$REMOTE_HOST" "cp $REMOTE_DIR/$service/${service}-grpc $REMOTE_DIR/$service/${service}-grpc.bak.$VERSION"
                echo "       已备份 ${service}-grpc 到 ${service}-grpc.bak.$VERSION"
            fi
        else
            echo "       远程目录 $REMOTE_DIR/$service 不存在"
        fi
    done
    echo "远程二进制文件备份完成！"
}

# 恢复远程二进制文件
restore_binaries() {
    local restore_version=$1
    
    if [ -z "$restore_version" ]; then
        echo "错误：请指定恢复版本"
        echo "用法: $0 restore <version> [services]"
        exit 1
    fi
    
    echo "恢复远程二进制文件（版本: $restore_version）..."
    for service in "${services[@]}"; do
        echo "   恢复 $service..."
        # 检查远程服务目录是否存在
        if ssh "$REMOTE_USER@$REMOTE_HOST" "test -d $REMOTE_DIR/$service"; then
            # 恢复http二进制文件
            if ssh "$REMOTE_USER@$REMOTE_HOST" "test -f $REMOTE_DIR/$service/${service}-http.bak.$restore_version"; then
                ssh "$REMOTE_USER@$REMOTE_HOST" "cp $REMOTE_DIR/$service/${service}-http.bak.$restore_version $REMOTE_DIR/$service/${service}-http"
                echo "       已恢复 ${service}-http 从 ${service}-http.bak.$restore_version"
            else
                echo "       备份文件 ${service}-http.bak.$restore_version 不存在"
            fi
            # 恢复grpc二进制文件
            if ssh "$REMOTE_USER@$REMOTE_HOST" "test -f $REMOTE_DIR/$service/${service}-grpc.bak.$restore_version"; then
                ssh "$REMOTE_USER@$REMOTE_HOST" "cp $REMOTE_DIR/$service/${service}-grpc.bak.$restore_version $REMOTE_DIR/$service/${service}-grpc"
                echo "       已恢复 ${service}-grpc 从 ${service}-grpc.bak.$restore_version"
            else
                echo "       备份文件 ${service}-grpc.bak.$restore_version 不存在"
            fi
        else
            echo "       远程目录 $REMOTE_DIR/$service 不存在"
        fi
    done
    echo "远程二进制文件恢复完成！"
}

# 列出备份版本
list_backups() {
    echo "列出远程备份文件..."
    for service in "${services[@]}"; do
        echo "   $service 的备份："
        # 检查远程服务目录是否存在
        if ssh "$REMOTE_USER@$REMOTE_HOST" "test -d $REMOTE_DIR/$service"; then
            # 列出备份文件
            backups=$(ssh "$REMOTE_USER@$REMOTE_HOST" "ls -la $REMOTE_DIR/$service/*bak.* 2>/dev/null || true")
            if [ -n "$backups" ]; then
                echo "$backups"
            else
                echo "       无备份文件"
            fi
        else
            echo "       远程目录 $REMOTE_DIR/$service 不存在"
        fi
    done
    echo "备份列表获取完成！"
}

# 发布新的二进制文件
deploy_binaries() {
    echo "发布新的二进制文件..."
    for service in "${services[@]}"; do
        echo "   发布 $service..."
        # 检查本地二进制文件是否存在
        if [ -f "$LOCAL_DIR/bin/${service}-http" ]; then
            # 确保远程目录存在
            ssh "$REMOTE_USER@$REMOTE_HOST" "mkdir -p $REMOTE_DIR/$service"
            echo "       已创建远程目录 $REMOTE_DIR/$service"
            # 复制二进制文件（先上传到tmp目录，再移动到目标目录）
            echo "       上传 $LOCAL_DIR/bin/${service}-http 到 $REMOTE_USER@$REMOTE_HOST:/tmp/"
            scp "$LOCAL_DIR/bin/${service}-http" "$REMOTE_USER@$REMOTE_HOST:/tmp/"
            echo "       已上传 ${service}-http 到 /tmp/"
            ssh "$REMOTE_USER@$REMOTE_HOST" "mv /tmp/${service}-http $REMOTE_DIR/$service/"
            echo "       已发布 ${service}-http"
        else
            echo "       本地文件 $LOCAL_DIR/bin/${service}-http 不存在"
        fi
        if [ -f "$LOCAL_DIR/bin/${service}-grpc" ]; then
            # 复制grpc二进制文件（先上传到tmp目录，再移动到目标目录）
            scp "$LOCAL_DIR/bin/${service}-grpc" "$REMOTE_USER@$REMOTE_HOST:/tmp/"
            ssh "$REMOTE_USER@$REMOTE_HOST" "mv /tmp/${service}-grpc $REMOTE_DIR/$service/"
            echo "       已发布 ${service}-grpc"
        fi
    done
    echo "二进制文件发布完成！"
}

# 发布配置文件
deploy_configs() {
    echo "发布配置文件..."
    for service in "${services[@]}"; do
        echo "   发布 $service 配置..."
        # 确保远程目录存在
        ssh "$REMOTE_USER@$REMOTE_HOST" "mkdir -p $REMOTE_DIR/$service/configs"
        # 复制配置文件
        if [ -f "$LOCAL_DIR/configs/$service/config.yaml" ]; then
            scp "$LOCAL_DIR/configs/$service/config.yaml" "$REMOTE_USER@$REMOTE_HOST:$REMOTE_DIR/$service/"
            echo "       已发布 config.yaml"
        fi
        if [ -f "$LOCAL_DIR/configs/$service/configs/config.yaml" ]; then
            scp "$LOCAL_DIR/configs/$service/configs/config.yaml" "$REMOTE_USER@$REMOTE_HOST:$REMOTE_DIR/$service/configs/"
            echo "       已发布 configs/config.yaml"
        fi
    done
    echo "配置文件发布完成！"
}

# 主函数
main() {
    local action=$1
    local version=
    local specified_services=()
    
    # 处理参数
    if [ "$action" = "restore" ]; then
        version=$2
        specified_services=(${@:3})
    else
        specified_services=(${@:2})
    fi
    
    # 加载服务列表（如果指定了服务）
    if [ ${#specified_services[@]} -gt 0 ]; then
        load_services "${specified_services[@]}"
    else
        load_services
    fi
    
    case "$action" in
        "backup")
            backup_remote_binaries
            ;;
        "deploy")
            backup_remote_binaries
            deploy_binaries
            # deploy_configs
            ;;
        "deploy-binaries")
            backup_remote_binaries
            deploy_binaries
            ;;
        "deploy-configs")
            # deploy_configs
            ;;
        "restore")
            restore_binaries "$version"
            ;;
        "list-backups")
            list_backups
            ;;
        *)
            echo "用法: $0 [backup|deploy|deploy-binaries|deploy-configs|restore|list-backups] [version] [services]"
            echo "  backup: 仅备份远程二进制文件"
            echo "  deploy: 备份并发布二进制文件和配置文件"
            echo "  deploy-binaries: 备份并发布二进制文件"
            echo "  deploy-configs: 仅发布配置文件"
            echo "  restore: 从备份恢复二进制文件"
            echo "  list-backups: 列出所有备份文件"
            echo "  version: 恢复操作时指定的备份版本"
            echo "  services: 可选，指定要操作的服务列表"
            exit 1
            ;;
    esac
    
    echo "部署操作完成！"
}

# 执行主函数
main "$@"
