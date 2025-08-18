#!/bin/bash
set -e

source $(dirname $0)/env.sh

# 执行数据库迁移
services_with_migrations=("auth-service" "user-service" "course-service" "file-service" "order-service" "payment-service")

for service in "${services_with_migrations[@]}"; do
    echo "执行 $service 数据库迁移..."
    cd services/$service
    if [ -f cmd/migrate/main.go ]; then
        go run cmd/migrate/main.go
    elif [ -d migrations ]; then
        # 假设有go-migrate工具可用
        migrate_cmd="go-migrate -path=migrations/ -database=\"mysql://$DB_USERNAME:$DB_PASSWORD@tcp($DB_HOST:$DB_PORT)/$DB_NAME\" up"
        echo "执行: $migrate_cmd"
        eval $migrate_cmd
    fi
    cd -
done

echo "所有数据库迁移完成！"