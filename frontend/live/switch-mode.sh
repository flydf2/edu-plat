#!/bin/bash

# 开发模式快速切换脚本
# 用法: ./switch-mode.sh [real|mock]

set -e

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo "🔄 开发模式切换工具"
echo "=================="

MODE=${1:-real}

case $MODE in
    "real"|"production"|"prod")
        echo -e "${YELLOW}🚀 切换到真实API模式...${NC}"
        
        cat > .env.local << EOF
# 本地开发配置 - 真实API模式
VITE_USE_REAL_API=true
VITE_MOCK_API=false
VITE_DEV_TOOLS=true
VITE_LOG_LEVEL=debug

# 其他配置继承自 .env.development
EOF
        
        echo -e "${GREEN}✅ 已切换到真实API模式${NC}"
        echo "📋 当前配置:"
        echo "  - 使用真实API: ✅"
        echo "  - 使用模拟数据: ❌"
        echo "  - 开发工具: ✅"
        ;;
        
    "mock"|"dev"|"development")
        echo -e "${YELLOW}🧪 切换到模拟数据模式...${NC}"
        
        cat > .env.local << EOF
# 本地开发配置 - 模拟数据模式
VITE_USE_REAL_API=false
VITE_MOCK_API=true
VITE_DEV_TOOLS=true
VITE_LOG_LEVEL=debug

# 其他配置继承自 .env.development
EOF
        
        echo -e "${GREEN}✅ 已切换到模拟数据模式${NC}"
        echo "📋 当前配置:"
        echo "  - 使用真实API: ❌"
        echo "  - 使用模拟数据: ✅"
        echo "  - 开发工具: ✅"
        ;;
        
    "clean"|"remove"|"reset")
        echo -e "${YELLOW}🧹 清除本地配置...${NC}"
        
        if [ -f ".env.local" ]; then
            rm .env.local
            echo -e "${GREEN}✅ 已删除 .env.local${NC}"
        else
            echo -e "${YELLOW}⚠️  .env.local 不存在${NC}"
        fi
        
        echo "📋 将使用默认配置 (.env.development)"
        ;;
        
    *)
        echo -e "${RED}❌ 错误: 不支持的模式 '$MODE'${NC}"
        echo ""
        echo "🔧 支持的模式:"
        echo "  real, production, prod  - 真实API模式"
        echo "  mock, dev, development  - 模拟数据模式"
        echo "  clean, remove, reset    - 清除本地配置"
        echo ""
        echo "💡 用法示例:"
        echo "  ./switch-mode.sh real   # 切换到真实API"
        echo "  ./switch-mode.sh mock   # 切换到模拟数据"
        echo "  ./switch-mode.sh clean  # 恢复默认配置"
        exit 1
        ;;
esac

echo ""
echo -e "${YELLOW}📝 下一步操作:${NC}"

# 检查开发服务器是否运行
if pgrep -f "vite.*300[0-9]" > /dev/null; then
    echo "1. 重启开发服务器以应用新配置"
    echo "   - 停止当前服务器 (Ctrl+C)"
    echo "   - 运行: npm run dev"
else
    echo "1. 启动开发服务器: npm run dev"
fi

echo "2. 检查浏览器控制台确认配置"
echo ""
echo -e "${GREEN}🎉 模式切换完成!${NC}"