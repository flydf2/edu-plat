#!/bin/bash

# 配置验证脚本
# 检查项目配置是否正确设置

echo "🔍 家教平台直播客户端配置验证"
echo "============================="

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查计数
TOTAL_CHECKS=0
PASSED_CHECKS=0

# 检查函数
check_file() {
    local file=$1
    local description=$2
    local required=${3:-true}
    
    TOTAL_CHECKS=$((TOTAL_CHECKS + 1))
    
    if [ -f "$file" ]; then
        echo -e "${GREEN}✅ $description${NC}"
        PASSED_CHECKS=$((PASSED_CHECKS + 1))
        return 0
    else
        if [ "$required" = "true" ]; then
            echo -e "${RED}❌ $description (必需文件缺失)${NC}"
        else
            echo -e "${YELLOW}⚠️  $description (可选文件缺失)${NC}"
            PASSED_CHECKS=$((PASSED_CHECKS + 1))
        fi
        return 1
    fi
}

check_env_var() {
    local var_name=$1
    local description=$2
    local env_file=${3:-.env.development}
    
    TOTAL_CHECKS=$((TOTAL_CHECKS + 1))
    
    if [ -f "$env_file" ] && grep -q "^$var_name=" "$env_file"; then
        local value=$(grep "^$var_name=" "$env_file" | cut -d'=' -f2-)
        if [ -n "$value" ]; then
            echo -e "${GREEN}✅ $description: $value${NC}"
            PASSED_CHECKS=$((PASSED_CHECKS + 1))
            return 0
        fi
    fi
    
    echo -e "${RED}❌ $description (未在 $env_file 中找到或值为空)${NC}"
    return 1
}

check_port() {
    local port=$1
    local service=$2
    
    TOTAL_CHECKS=$((TOTAL_CHECKS + 1))
    
    if command -v curl >/dev/null 2>&1; then
        if curl -f http://localhost:$port/health >/dev/null 2>&1; then
            echo -e "${GREEN}✅ $service (端口 $port) 运行正常${NC}"
            PASSED_CHECKS=$((PASSED_CHECKS + 1))
            return 0
        else
            echo -e "${YELLOW}⚠️  $service (端口 $port) 未运行${NC}"
            return 1
        fi
    else
        echo -e "${YELLOW}⚠️  无法检查 $service (curl 命令不可用)${NC}"
        PASSED_CHECKS=$((PASSED_CHECKS + 1))
        return 1
    fi
}

echo -e "${BLUE}📁 检查配置文件...${NC}"
echo "----------------------------"

# 检查环境配置文件
check_file ".env" "通用环境配置"
check_file ".env.development" "开发环境配置"
check_file ".env.production" "生产环境配置"
check_file ".env.local" "本地环境配置" false
check_file ".env.template" "环境配置模板"

# 检查应用配置文件
check_file "src/config/app.ts" "应用配置文件"
check_file "src/config/constants.ts" "常量配置文件"
check_file "src/config/index.ts" "配置导出文件"

# 检查构建配置文件
check_file "vite.config.js" "Vite构建配置"
check_file "tsconfig.json" "TypeScript配置"
check_file "package.json" "项目配置文件"

# 检查部署配置文件
check_file "Dockerfile" "Docker配置"
check_file "nginx.conf" "Nginx配置"

# 检查脚本文件
check_file "start.sh" "启动脚本"
check_file "setup-config.sh" "配置脚本"

echo ""
echo -e "${BLUE}🔧 检查环境变量配置...${NC}"
echo "----------------------------"

# 检查开发环境变量
if [ -f ".env.development" ]; then
    check_env_var "VITE_LIVE_SERVICE_URL" "直播服务URL" ".env.development"
    check_env_var "VITE_AUTH_SERVICE_URL" "认证服务URL" ".env.development"
    check_env_var "VITE_USER_SERVICE_URL" "用户服务URL" ".env.development"
    check_env_var "VITE_STREAM_SERVER_URL" "流媒体服务URL" ".env.development"
    check_env_var "VITE_WS_URL" "WebSocket URL" ".env.development"
fi

echo ""
echo -e "${BLUE}🌐 检查后端服务状态...${NC}"
echo "----------------------------"

# 检查后端服务
check_port "8080" "认证/用户服务"
check_port "8098" "直播服务"

echo ""
echo -e "${BLUE}📦 检查项目依赖...${NC}"
echo "----------------------------"

TOTAL_CHECKS=$((TOTAL_CHECKS + 1))
if [ -d "node_modules" ]; then
    echo -e "${GREEN}✅ 项目依赖已安装${NC}"
    PASSED_CHECKS=$((PASSED_CHECKS + 1))
else
    echo -e "${RED}❌ 项目依赖未安装 (运行: npm install)${NC}"
fi

# 检查Node.js版本
TOTAL_CHECKS=$((TOTAL_CHECKS + 1))
if command -v node >/dev/null 2>&1; then
    NODE_VERSION=$(node -v | cut -d'v' -f2)
    MIN_VERSION="16.0.0"
    
    if [ "$(printf '%s\n' "$MIN_VERSION" "$NODE_VERSION" | sort -V | head -n1)" = "$MIN_VERSION" ]; then
        echo -e "${GREEN}✅ Node.js版本检查通过: v$NODE_VERSION${NC}"
        PASSED_CHECKS=$((PASSED_CHECKS + 1))
    else
        echo -e "${RED}❌ Node.js版本过低: v$NODE_VERSION (需要 >= v$MIN_VERSION)${NC}"
    fi
else
    echo -e "${RED}❌ Node.js 未安装${NC}"
fi

echo ""
echo "============================="
echo -e "${BLUE}📊 检查结果统计${NC}"
echo "============================="

if [ $PASSED_CHECKS -eq $TOTAL_CHECKS ]; then
    echo -e "${GREEN}🎉 所有检查通过! ($PASSED_CHECKS/$TOTAL_CHECKS)${NC}"
    echo ""
    echo -e "${GREEN}✨ 配置验证成功，可以开始开发!${NC}"
    echo ""
    echo "🚀 启动开发服务器:"
    echo "   ./start.sh"
    echo ""
    echo "🔗 访问地址:"
    echo "   http://localhost:3001"
    
    exit 0
else
    echo -e "${YELLOW}⚠️  部分检查未通过 ($PASSED_CHECKS/$TOTAL_CHECKS)${NC}"
    echo ""
    echo -e "${YELLOW}📝 建议操作:${NC}"
    
    if [ ! -f ".env.development" ]; then
        echo "1. 运行配置脚本: ./setup-config.sh dev"
    fi
    
    if [ ! -d "node_modules" ]; then
        echo "2. 安装依赖: npm install"
    fi
    
    echo "3. 检查后端服务是否启动"
    echo "4. 重新运行验证: ./verify-config.sh"
    
    exit 1
fi