#!/bin/bash

# 配置设置脚本
# 用法: ./setup-config.sh [environment]
# 环境: dev | test | staging | prod

set -e

echo "🔧 家教平台直播客户端配置设置"
echo "================================"

# 获取环境参数
ENV=${1:-dev}

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 检查当前目录
if [ ! -f "package.json" ]; then
    echo -e "${RED}❌ 错误: 请在项目根目录运行此脚本${NC}"
    exit 1
fi

echo -e "${YELLOW}📋 设置环境: $ENV${NC}"

# 根据环境创建配置文件
case $ENV in
    "dev"|"development")
        echo "🔨 设置开发环境配置..."
        cp .env.template .env.local 2>/dev/null || true
        
        # 设置开发环境变量
        cat > .env.local << EOF
# 本地开发环境配置
NODE_ENV=development
VITE_APP_TITLE=家教平台直播客户端[开发]
VITE_APP_VERSION=1.0.0-dev
VITE_APP_BASE_URL=/

# API 服务配置
VITE_API_BASE_URL=http://localhost:3001
VITE_LIVE_SERVICE_URL=http://localhost:8098/api/v1
VITE_AUTH_SERVICE_URL=http://localhost:8080/api/v1
VITE_USER_SERVICE_URL=http://localhost:8080/api/v1

# 流媒体服务配置
VITE_STREAM_SERVER_URL=http://localhost:8080
VITE_HLS_BASE_URL=http://localhost:8080/hls
VITE_FLV_BASE_URL=http://localhost:8080/flv

# WebSocket 配置
VITE_WS_URL=ws://localhost:8098/ws

# 开发调试配置
VITE_DEV_TOOLS=true
VITE_MOCK_API=false
VITE_LOG_LEVEL=debug

# 功能开关
VITE_ENABLE_PWA=false
VITE_ENABLE_ANALYTICS=false
VITE_ENABLE_ERROR_TRACKING=false
EOF
        echo -e "${GREEN}✅ 开发环境配置已创建: .env.local${NC}"
        ;;
        
    "test"|"testing")
        echo "🧪 设置测试环境配置..."
        
        read -p "请输入测试服务器域名 (例: test-api.your-domain.com): " TEST_DOMAIN
        
        if [ -z "$TEST_DOMAIN" ]; then
            echo -e "${RED}❌ 错误: 域名不能为空${NC}"
            exit 1
        fi
        
        cat > .env.test << EOF
# 测试环境配置
NODE_ENV=test
VITE_APP_TITLE=家教平台直播客户端[测试]
VITE_APP_VERSION=1.0.0-test
VITE_APP_BASE_URL=/

# API 服务配置
VITE_API_BASE_URL=https://$TEST_DOMAIN
VITE_LIVE_SERVICE_URL=https://$TEST_DOMAIN/api/v1
VITE_AUTH_SERVICE_URL=https://$TEST_DOMAIN/api/v1
VITE_USER_SERVICE_URL=https://$TEST_DOMAIN/api/v1

# 流媒体服务配置
VITE_STREAM_SERVER_URL=https://$TEST_DOMAIN
VITE_HLS_BASE_URL=https://$TEST_DOMAIN/hls
VITE_FLV_BASE_URL=https://$TEST_DOMAIN/flv

# WebSocket 配置
VITE_WS_URL=wss://$TEST_DOMAIN/ws

# 调试配置
VITE_DEV_TOOLS=true
VITE_MOCK_API=false
VITE_LOG_LEVEL=info

# 功能开关
VITE_ENABLE_PWA=false
VITE_ENABLE_ANALYTICS=false
VITE_ENABLE_ERROR_TRACKING=true
EOF
        echo -e "${GREEN}✅ 测试环境配置已创建: .env.test${NC}"
        ;;
        
    "staging"|"stage")
        echo "🚀 设置预发布环境配置..."
        
        read -p "请输入预发布服务器域名 (例: staging.your-domain.com): " STAGING_DOMAIN
        
        if [ -z "$STAGING_DOMAIN" ]; then
            echo -e "${RED}❌ 错误: 域名不能为空${NC}"
            exit 1
        fi
        
        cat > .env.staging << EOF
# 预发布环境配置
NODE_ENV=staging
VITE_APP_TITLE=家教平台直播客户端[预发布]
VITE_APP_VERSION=1.0.0-staging
VITE_APP_BASE_URL=/

# API 服务配置
VITE_API_BASE_URL=https://$STAGING_DOMAIN/api
VITE_LIVE_SERVICE_URL=https://$STAGING_DOMAIN/api/v1
VITE_AUTH_SERVICE_URL=https://$STAGING_DOMAIN/api/v1
VITE_USER_SERVICE_URL=https://$STAGING_DOMAIN/api/v1

# 流媒体服务配置
VITE_STREAM_SERVER_URL=https://$STAGING_DOMAIN/stream
VITE_HLS_BASE_URL=https://$STAGING_DOMAIN/hls
VITE_FLV_BASE_URL=https://$STAGING_DOMAIN/flv

# WebSocket 配置
VITE_WS_URL=wss://$STAGING_DOMAIN/ws

# 调试配置
VITE_DEV_TOOLS=false
VITE_MOCK_API=false
VITE_LOG_LEVEL=warn

# 功能开关
VITE_ENABLE_PWA=true
VITE_ENABLE_ANALYTICS=true
VITE_ENABLE_ERROR_TRACKING=true
EOF
        echo -e "${GREEN}✅ 预发布环境配置已创建: .env.staging${NC}"
        ;;
        
    "prod"|"production")
        echo "🏭 设置生产环境配置..."
        
        read -p "请输入生产服务器域名 (例: your-domain.com): " PROD_DOMAIN
        
        if [ -z "$PROD_DOMAIN" ]; then
            echo -e "${RED}❌ 错误: 域名不能为空${NC}"
            exit 1
        fi
        
        # 检查是否覆盖现有的生产配置
        if [ -f ".env.production" ]; then
            read -p "⚠️  .env.production 已存在，是否覆盖? (y/N): " OVERWRITE
            if [ "$OVERWRITE" != "y" ] && [ "$OVERWRITE" != "Y" ]; then
                echo "取消操作"
                exit 0
            fi
        fi
        
        cat > .env.production << EOF
# 生产环境配置
NODE_ENV=production
VITE_APP_TITLE=家教平台直播客户端
VITE_APP_VERSION=1.0.0
VITE_APP_BASE_URL=/

# API 服务配置 (使用相对路径，通过nginx代理)
VITE_API_BASE_URL=/api
VITE_LIVE_SERVICE_URL=/api/v1
VITE_AUTH_SERVICE_URL=/api/v1
VITE_USER_SERVICE_URL=/api/v1

# 流媒体服务配置
VITE_STREAM_SERVER_URL=/stream
VITE_HLS_BASE_URL=/hls
VITE_FLV_BASE_URL=/flv

# WebSocket 配置
VITE_WS_URL=wss://$PROD_DOMAIN/ws

# 生产优化配置
VITE_DEV_TOOLS=false
VITE_MOCK_API=false
VITE_LOG_LEVEL=error

# 功能开关
VITE_ENABLE_PWA=true
VITE_ENABLE_ANALYTICS=true
VITE_ENABLE_ERROR_TRACKING=true
EOF
        echo -e "${GREEN}✅ 生产环境配置已创建: .env.production${NC}"
        ;;
        
    *)
        echo -e "${RED}❌ 错误: 不支持的环境 '$ENV'${NC}"
        echo "支持的环境: dev, test, staging, prod"
        exit 1
        ;;
esac

# 显示下一步操作
echo ""
echo -e "${YELLOW}📝 下一步操作:${NC}"
case $ENV in
    "dev"|"development")
        echo "1. 启动后端服务 (端口 8080, 8098)"
        echo "2. 运行: npm run dev"
        echo "3. 访问: http://localhost:3001"
        ;;
    "test"|"testing")
        echo "1. 确保测试服务器正在运行"
        echo "2. 运行: npm run build"
        echo "3. 部署构建产物到测试服务器"
        ;;
    "staging"|"stage"|"prod"|"production")
        echo "1. 检查 nginx.conf 配置"
        echo "2. 运行: npm run build"
        echo "3. 部署构建产物到服务器"
        echo "4. 配置nginx反向代理"
        ;;
esac

echo ""
echo -e "${GREEN}🎉 配置设置完成!${NC}"