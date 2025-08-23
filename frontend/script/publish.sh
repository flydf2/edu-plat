#!/bin/bash

# 进入项目根目录
root_dir=/System/Volumes/Data/webcode/service-edt-plat/frontend
cd $root_dir

# 构建项目
npm run build

# 将构建后的文件上传到服务器
../tools/scp-to-all.sh ./dist /www/wwwroot/edu.eluup.com/frontend/