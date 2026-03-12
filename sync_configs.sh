#!/bin/bash

# 读取远程配置文件列表
while read -r remote_file; do
    # 替换路径前缀，得到本地文件路径
    local_file="${remote_file/\/www\/wwwroot\/edu.eluup.com\/configs\//./configs/}"
    
    # 创建本地目录
    local_dir="$(dirname "$local_file")"
    mkdir -p "$local_dir"
    
    # 复制文件
    echo "复制 $remote_file 到 $local_file"
    scp "root@123.56.22.187:$remote_file" "$local_file"
done < remote_configs.txt

echo "配置文件同步完成！"
