#!/bin/bash

# 学银在线课程爬虫启动脚本
# 支持自动环境检查和虚拟环境管理

# 设置脚本目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# 版本信息
VERSION="1.0.0"

# 打印带颜色的消息
print_message() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# 打印标题
print_title() {
    echo ""
    print_message $GREEN "=========================================="
    print_message $GREEN "学银在线课程爬虫启动脚本 v$VERSION"
    print_message $GREEN "=========================================="
    echo ""
}

# 检查Python环境
check_python() {
    print_message $BLUE "🔍 检查Python环境..."
    
    if command -v python3 &> /dev/null; then
        PYTHON_CMD="python3"
        print_message $GREEN "✅ 找到Python3: $(python3 --version)"
    elif command -v python &> /dev/null; then
        PYTHON_CMD="python"
        print_message $GREEN "✅ 找到Python: $(python --version)"
    else
        print_message $RED "❌ 错误: 未找到Python环境，请先安装Python 3.7+"
        exit 1
    fi
    
    # 检查Python版本
    local version=$($PYTHON_CMD -c "import sys; print('.'.join(map(str, sys.version_info[:2])))")
    local major=$(echo $version | cut -d. -f1)
    local minor=$(echo $version | cut -d. -f2)
    
    if [ "$major" -lt 3 ] || ([ "$major" -eq 3 ] && [ "$minor" -lt 7 ]); then
        print_message $RED "❌ 错误: Python版本过低，需要Python 3.7+，当前版本: $version"
        exit 1
    fi
    
    print_message $GREEN "✅ Python版本检查通过: $version"
}

# 检查虚拟环境
check_virtual_environment() {
    print_message $BLUE "🔍 检查虚拟环境..."
    
    if [[ "$VIRTUAL_ENV" == "$SCRIPT_DIR/venv" ]]; then
        print_message $GREEN "✅ 虚拟环境已激活: $VIRTUAL_ENV"
        return 0
    fi
    
    if [ -d "venv" ]; then
        print_message $YELLOW "⚠️  发现虚拟环境，正在激活..."
        source venv/bin/activate
        if [[ "$VIRTUAL_ENV" == "$SCRIPT_DIR/venv" ]]; then
            print_message $GREEN "✅ 虚拟环境激活成功"
            return 0
        else
            print_message $RED "❌ 虚拟环境激活失败"
            return 1
        fi
    else
        print_message $YELLOW "⚠️  未找到虚拟环境，正在创建..."
        create_virtual_environment
    fi
}

# 创建虚拟环境
create_virtual_environment() {
    print_message $BLUE "🔧 创建Python虚拟环境..."
    
    if ! $PYTHON_CMD -m venv venv; then
        print_message $RED "❌ 虚拟环境创建失败"
        exit 1
    fi
    
    print_message $GREEN "✅ 虚拟环境创建成功"
    
    # 激活虚拟环境
    source venv/bin/activate
    
    # 升级pip
    print_message $BLUE "⬆️  升级pip..."
    if ! pip install --upgrade pip; then
        print_message $YELLOW "⚠️  pip升级失败，继续使用当前版本"
    else
        print_message $GREEN "✅ pip升级成功"
    fi
}

# 检查依赖包
check_dependencies() {
    print_message $BLUE "🔍 检查Python依赖包..."
    
    if [ ! -f "requirements.txt" ]; then
        print_message $RED "❌ 错误: 未找到requirements.txt文件"
        exit 1
    fi
    
    # 检查是否已安装依赖
    local missing_deps=()
    
    while IFS= read -r package; do
        # 跳过注释和空行
        [[ $package =~ ^[[:space:]]*# ]] && continue
        [[ -z "${package// }" ]] && continue
        
        # 提取包名（去掉版本号）
        local pkg_name=$(echo $package | cut -d'=' -f1 | cut -d'<' -f1 | cut -d'>' -f1 | cut -d'~' -f1)
        
        if ! python -c "import $pkg_name" &> /dev/null; then
            missing_deps+=("$package")
        fi
    done < requirements.txt
    
    if [ ${#missing_deps[@]} -gt 0 ]; then
        print_message $YELLOW "⚠️  发现缺失的依赖包，正在安装..."
        print_message $BLUE "📦 缺失的包: ${missing_deps[*]}"
        
        if ! pip install -r requirements.txt; then
            print_message $RED "❌ 错误: 依赖包安装失败"
            exit 1
        fi
        
        print_message $GREEN "✅ 依赖包安装完成"
    else
        print_message $GREEN "✅ 所有依赖包已安装"
    fi
}

# 创建输出目录
create_directories() {
    print_message $BLUE "📁 创建必要的目录..."
    
    mkdir -p data
    mkdir -p logs
    
    print_message $GREEN "✅ 目录创建完成"
}

# 运行测试
run_tests() {
    print_message $BLUE "🧪 运行功能测试..."
    
    if python test_spider.py; then
        print_message $GREEN "✅ 所有测试通过！"
        return 0
    else
        print_message $YELLOW "⚠️  部分测试失败，但继续运行爬虫..."
        return 1
    fi
}

# 显示帮助信息
show_help() {
    print_title
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -h, --help              显示此帮助信息"
    echo "  -d, --dry-run           试运行模式（不实际爬取）"
    echo "  -p, --max-pages NUM     设置最大页数"
    echo "  -o, --output FORMAT     设置输出格式 (json/csv/excel/all)"
    echo "  -v, --verbose           详细输出模式"
    echo "  -c, --config FILE       指定配置文件"
    echo "  -t, --test              运行测试后退出"
    echo "  --fix-chrome            修复ChromeDriver问题"
    echo "  --version               显示版本信息"
    echo ""
    echo "示例:"
    echo "  $0                      # 使用默认配置运行"
    echo "  $0 -p 50               # 限制最大页数为50"
    echo "  $0 -o json             # 只输出JSON格式"
    echo "  $0 -d                  # 试运行模式"
    echo "  $0 -t                  # 运行测试"
    echo ""
    echo "环境管理:"
    echo "  source activate_venv.sh # 激活虚拟环境"
    echo "  deactivate              # 退出虚拟环境"
    echo ""
}

# 显示版本信息
show_version() {
    print_title
    echo "版本: $VERSION"
    if command -v python3 &> /dev/null; then
        echo "Python: $(python3 --version)"
    elif command -v python &> /dev/null; then
        echo "Python: $(python --version)"
    else
        echo "Python: 未找到"
    fi
    echo "路径: $SCRIPT_DIR"
    echo ""
}

# 检查ChromeDriver版本
check_chromedriver() {
    print_message $BLUE "🔍 检查ChromeDriver版本..."
    
    # 检查Chrome浏览器版本（优先检测Chrome for Testing）
    local chrome_version=""
    local chrome_path=""
    
    # 优先检测Chrome for Testing（macOS）
    if [ -d "/Applications/Google Chrome for Testing.app" ]; then
        chrome_path="/Applications/Google Chrome for Testing.app"
        chrome_version=$(defaults read "/Applications/Google Chrome for Testing.app/Contents/Info.plist" CFBundleShortVersionString 2>/dev/null || echo "")
        if [ -n "$chrome_version" ]; then
            print_message $GREEN "✅ 检测到Chrome for Testing版本: $chrome_version"
        fi
    fi
    
    # 如果没有Chrome for Testing，检测普通Chrome
    if [ -z "$chrome_version" ] && [ -d "/Applications/Google Chrome.app" ]; then
        chrome_path="/Applications/Google Chrome.app"
        chrome_version=$(defaults read "/Applications/Google Chrome.app/Contents/Info.plist" CFBundleShortVersionString 2>/dev/null || echo "")
        if [ -n "$chrome_version" ]; then
            print_message $GREEN "✅ 检测到Chrome版本: $chrome_version"
        fi
    fi
    
    # Linux系统检测
    if [ -z "$chrome_version" ] && command -v google-chrome &> /dev/null; then
        chrome_path=$(which google-chrome)
        chrome_version=$(google-chrome --version | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        if [ -n "$chrome_version" ]; then
            print_message $GREEN "✅ 检测到Chrome版本: $chrome_version"
        fi
    fi
    
    if [ -z "$chrome_version" ] && command -v google-chrome-stable &> /dev/null; then
        chrome_path=$(which google-chrome-stable)
        chrome_version=$(google-chrome-stable --version | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        if [ -n "$chrome_version" ]; then
            print_message $GREEN "✅ 检测到Chrome版本: $chrome_version"
        fi
    fi
    
    if [ -n "$chrome_version" ]; then
        # 检查ChromeDriver版本兼容性
        if command -v chromedriver &> /dev/null; then
            local driver_version=$(chromedriver --version | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
            if [ -n "$driver_version" ]; then
                print_message $BLUE "📋 当前ChromeDriver版本: $driver_version"
                
                # 简单的版本兼容性检查（主版本号应该匹配）
                local chrome_major=$(echo $chrome_version | cut -d. -f1)
                local driver_major=$(echo $driver_version | cut -d. -f1)
                
                if [ "$chrome_major" != "$driver_major" ]; then
                    print_message $YELLOW "⚠️  ChromeDriver版本不匹配，建议更新"
                    print_message $BLUE "💡 提示: 爬虫会自动下载匹配的ChromeDriver"
                else
                    print_message $GREEN "✅ ChromeDriver版本兼容"
                fi
            fi
        else
            print_message $BLUE "📋 未找到系统ChromeDriver，爬虫将自动下载"
        fi
        
        # 检查webdriver-manager是否已下载ChromeDriver
        if [ -d "$HOME/.wdm" ]; then
            local wdm_drivers=$(find "$HOME/.wdm" -name "chromedriver" -type f 2>/dev/null | head -1)
            if [ -n "$wdm_drivers" ]; then
                print_message $GREEN "✅ 发现webdriver-manager下载的ChromeDriver: $wdm_drivers"
                local wdm_version=$($wdm_drivers --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
                if [ -n "$wdm_version" ]; then
                    print_message $BLUE "📋 webdriver-manager ChromeDriver版本: $wdm_version"
                fi
            fi
        fi
    else
        print_message $YELLOW "⚠️  无法检测Chrome版本，但爬虫会尝试自动处理"
    fi
}

# 修复ChromeDriver问题
fix_chromedriver() {
    print_message $BLUE "🔧 尝试修复ChromeDriver问题..."
    
    # 清理旧的ChromeDriver缓存
    if [ -d "$HOME/.wdm" ]; then
        print_message $BLUE "🧹 清理ChromeDriver缓存..."
        rm -rf "$HOME/.wdm"
    fi
    
    # 重新安装webdriver-manager
    print_message $BLUE "⬆️  重新安装webdriver-manager..."
    if pip install --upgrade --force-reinstall webdriver-manager; then
        print_message $GREEN "✅ webdriver-manager更新成功"
    else
        print_message $YELLOW "⚠️  webdriver-manager更新失败，继续使用当前版本"
    fi
}

# 主函数
main() {
    # 解析命令行参数
    local dry_run=false
    local max_pages=""
    local output_format=""
    local verbose=false
    local config_file=""
    local run_test_only=false
    local fix_chrome=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_help
                exit 0
                ;;
            --version)
                show_version
                exit 0
                ;;
            -d|--dry-run)
                dry_run=true
                shift
                ;;
            -p|--max-pages)
                max_pages="$2"
                shift 2
                ;;
            -o|--output)
                output_format="$2"
                shift 2
                ;;
            -v|--verbose)
                verbose=true
                shift
                ;;
            -c|--config)
                config_file="$2"
                shift 2
                ;;
            -t|--test)
                run_test_only=true
                shift
                ;;
            --fix-chrome)
                fix_chrome=true
                shift
                ;;
            *)
                print_message $RED "❌ 未知参数: $1"
                show_help
                exit 1
                ;;
        esac
    done
    
    # 显示标题
    print_title
    
    # 环境检查
    check_python
    check_virtual_environment
    check_dependencies
    check_chromedriver
    create_directories
    
    # 如果只是运行测试
    if [ "$run_test_only" = true ]; then
        run_tests
        exit $?
    fi

    # 修复ChromeDriver问题
    if [ "$fix_chrome" = true ]; then
        print_message $BLUE "🔧 修复ChromeDriver问题..."
        fix_chromedriver
        print_message $GREEN "✅ ChromeDriver问题修复完成"
    fi
    
    # 运行测试（可选）
    if [ "$dry_run" = false ]; then
        print_message $BLUE "🧪 运行快速测试..."
        if ! python test_spider.py > /dev/null 2>&1; then
            print_message $YELLOW "⚠️  测试失败，但继续运行爬虫..."
        else
            print_message $GREEN "✅ 快速测试通过"
        fi
    fi
    
    # 构建命令
    local cmd="python run_spider.py"
    
    if [ "$dry_run" = true ]; then
        cmd="$cmd --dry-run"
    fi
    
    if [ -n "$max_pages" ]; then
        cmd="$cmd --max-pages $max_pages"
    fi
    
    if [ -n "$output_format" ]; then
        cmd="$cmd --output $output_format"
    fi
    
    if [ "$verbose" = true ]; then
        cmd="$cmd --log-level DEBUG"
    fi
    
    if [ -n "$config_file" ]; then
        cmd="$cmd --config $config_file"
    fi
    
    print_message $BLUE "🚀 执行命令: $cmd"
    echo ""
    
    # 执行爬虫
    if eval $cmd; then
        print_message $GREEN "🎉 爬虫运行完成！"
        print_message $BLUE "📁 输出文件保存在 data/ 目录中"
        print_message $BLUE "📝 日志文件保存在 logs/ 目录中"
        
        # 显示输出文件
        if [ -d "data" ]; then
            local output_files=$(ls -la data/ | grep -E "\.(json|csv|xlsx)$" | wc -l)
            if [ $output_files -gt 0 ]; then
                print_message $GREEN "📊 发现 $output_files 个输出文件"
                ls -la data/*.{json,csv,xlsx} 2>/dev/null | head -5
            fi
        fi
    else
        print_message $RED "❌ 爬虫运行失败！"
        print_message $YELLOW "💡 提示: 可以尝试以下方法"
        print_message $YELLOW "   1. 检查网络连接"
        print_message $YELLOW "   2. 使用 --dry-run 模式测试"
        print_message $YELLOW "   3. 查看日志文件了解详细错误"
        exit 1
    fi
}

# 信号处理
trap 'echo -e "\n${YELLOW}⚠️  用户中断，正在清理...${NC}"; exit 1' INT TERM

# 运行主函数
main "$@"
