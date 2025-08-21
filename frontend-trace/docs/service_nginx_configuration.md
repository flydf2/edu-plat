# frontend-trace Nginx 配置文档

## 配置概述
此文档记录了 frontend-trace 项目的 Nginx 配置信息，包括服务器设置、静态文件服务、API 代理和其他相关配置。

## 配置文件路径
- 配置文件位置：`/System/Volumes/Data/webcode/service-edt-plat/frontend-trace/nginx/frontend-trace.conf`
- Nginx 符号链接：`/usr/local/etc/nginx/servers/frontend-trace.conf` → `/System/Volumes/Data/webcode/service-edt-plat/frontend-trace/nginx/frontend-trace.conf`

## 主要配置项

### 服务器基本设置
```nginx
server {
    # 监听端口
    listen 9009;
    # 服务器名称
    server_name localhost;
    
    # 设置字符集
    charset utf-8;
}
```

### 日志配置
```nginx
# 访问日志配置
access_log  /data/logs/frontend-trace.access.log;
error_log  /data/logs/frontend-trace.error.log error;
```

### 静态文件服务
```nginx
# 根目录指向构建后的静态文件目录
root /System/Volumes/Data/webcode/service-edt-plat/frontend-trace/dist;
index index.html;

# 处理所有请求，用于单页应用路由
location / {
    try_files $uri $uri/ /index.html;
}

# 静态文件缓存设置
location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
    expires 30d;
    add_header Cache-Control "public, max-age=2592000";
}
```

### 错误页面配置
```nginx
# 错误页面配置
error_page 404 /index.html;
error_page 500 502 503 504 /50x.html;
location = /50x.html {
    root /System/Volumes/Data/webcode/service-edt-plat/frontend-trace/dist;
}
```

### API 代理配置
```nginx
# API 请求代理到后端服务
location /api {
    proxy_pass http://localhost:8097;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

## 访问方式
配置完成后，可以通过以下方式访问 frontend-trace 应用：
- URL: `http://localhost:9009`

## 配置验证
已通过 `nginx -t` 命令验证配置语法正确：
```
nginx: the configuration file /usr/local/etc/nginx/nginx.conf syntax is ok
nginx: configuration file /usr/local/etc/nginx/nginx.conf test is successful
```

## Nginx 服务管理
- 重启 Nginx 服务：`sudo nginx -s reload`
- 检查 Nginx 配置：`nginx -t`

## 注意事项
1. 确保 `/data/logs/` 目录存在并有写权限
2. 确保后端服务在 `http://localhost:8097` 可访问
3. 静态文件缓存设置为 30 天，适用于不经常变更的资源
4. 单页应用路由配置确保刷新页面时不会出现 404 错误