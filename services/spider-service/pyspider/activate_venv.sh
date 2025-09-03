#!/bin/bash

# 学银在线爬虫虚拟环境激活脚本

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# 虚拟环境路径
VENV_PATH="$SCRIPT_DIR/venv"

# 颜色定义
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}==========================================${NC}"
echo -e "${BLUE}学银在线爬虫虚拟环境激活${NC}"
echo -e "${BLUE}==========================================${NC}"

# 检查虚拟环境是否存在
if [ ! -d "$VENV_PATH" ]; then
    echo "错误: 虚拟环境不存在，请先运行以下命令创建："
    echo "python3 -m venv venv"
    exit 1
fi

# 检查虚拟环境是否已激活
if [[ "$VIRTUAL_ENV" == "$VENV_PATH" ]]; then
    echo -e "${GREEN}虚拟环境已经激活！${NC}"
    echo "当前Python路径: $(which python)"
    echo "Python版本: $(python --version)"
    echo ""
    echo "可用的命令:"
    echo "  python run_spider.py --help     # 查看爬虫帮助"
    echo "  python run_spider.py --dry-run  # 试运行模式"
    echo "  python test_spider.py           # 运行测试"
    echo "  ./start.sh                      # 使用Shell脚本运行"
    return 0
fi

# 激活虚拟环境
echo "正在激活虚拟环境..."
source "$VENV_PATH/bin/activate"

if [ $? -eq 0 ]; then
    echo -e "${GREEN}虚拟环境激活成功！${NC}"
    echo "当前Python路径: $(which python)"
    echo "Python版本: $(python --version)"
    echo ""
    echo "可用的命令:"
    echo "  python run_spider.py --help     # 查看爬虫帮助"
    echo "  python run_spider.py --dry-run  # 试运行模式"
    echo "  python test_spider.py           # 运行测试"
    echo "  ./start.sh                      # 使用Shell脚本运行"
    echo ""
    echo "提示: 使用 'deactivate' 命令可以退出虚拟环境"
else
    echo "错误: 虚拟环境激活失败"
    exit 1
fi
