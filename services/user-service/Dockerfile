# 构建阶段
FROM golang:1.21-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 生成gRPC代码
RUN chmod +x ./scripts/generate_grpc.sh && ./scripts/generate_grpc.sh

# 构建HTTP服务器
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ./bin/http ./cmd/http

# 构建gRPC服务器
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ./bin/grpc ./cmd/grpc

# 运行阶段
FROM alpine:3.18

# 设置工作目录
WORKDIR /app

# 复制构建产物
COPY --from=builder /app/bin/http /app/bin/grpc ./bin/
COPY --from=builder /app/configs ./configs/
COPY --from=builder /app/migrations ./migrations/

# 暴露端口
EXPOSE 8080 50051

# 设置环境变量
ENV APP_ENV=production

# 启动脚本
COPY <<'EOF' /app/start.sh
#!/bin/sh

# 等待MySQL和Redis就绪
wait_for_service() {
  local service_name=$1
  local host=$2
  local port=$3
  local max_retries=30
  local retry_count=0

  echo "等待$service_name就绪..."
  while ! nc -z $host $port; do
    retry_count=$((retry_count + 1))
    if [ $retry_count -ge $max_retries ]; then
      echo "$service_name未在指定时间内就绪，退出"
      exit 1
    fi
    sleep 1
  done
  echo "$service_name已就绪"
}

# 等待MySQL和Redis
wait_for_service "MySQL" "$DB_HOST" "$DB_PORT"
wait_for_service "Redis" "$REDIS_HOST" "$REDIS_PORT"

# 启动HTTP和gRPC服务器
echo "启动HTTP服务器..."
./bin/http &

echo "启动gRPC服务器..."
./bin/grpc
EOF

# 给启动脚本添加执行权限
RUN chmod +x /app/start.sh

# 安装netcat用于服务健康检查
RUN apk --no-cache add netcat-openbsd

# 启动服务
CMD ["/app/start.sh"]