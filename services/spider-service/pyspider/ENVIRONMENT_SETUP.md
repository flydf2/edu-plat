# 学银在线爬虫环境配置说明

## 环境要求

### 系统要求
- **操作系统**: macOS 10.13+, Linux, Windows 10+
- **Python版本**: Python 3.7+ (推荐 Python 3.9+)
- **内存**: 至少 2GB RAM
- **磁盘空间**: 至少 500MB 可用空间

### 浏览器要求
- **Chrome浏览器**: 最新版本 (爬虫会自动下载对应的ChromeDriver)
- 或者 **Chromium**: 开源版本

## 环境配置步骤

### 1. 创建虚拟环境

```bash
# 进入项目目录
cd services/spider-service/pyspider

# 创建Python虚拟环境
python3 -m venv venv

# 激活虚拟环境
source venv/bin/activate  # macOS/Linux
# 或者
venv\Scripts\activate     # Windows
```

### 2. 安装依赖包

```bash
# 确保虚拟环境已激活 (命令行前面应该有 (venv))
pip install --upgrade pip
pip install -r requirements.txt
```

### 3. 验证环境

```bash
# 运行测试脚本
python test_spider.py

# 如果所有测试通过，说明环境配置成功
```

## 快速启动

### 使用激活脚本 (推荐)

```bash
# 给脚本添加执行权限 (仅首次)
chmod +x activate_venv.sh

# 激活虚拟环境
source activate_venv.sh

# 现在可以使用爬虫了
python run_spider.py --help
```

### 手动激活

```bash
# 每次使用前都需要激活虚拟环境
source venv/bin/activate

# 使用完毕后可以退出
deactivate
```

## 环境变量配置

### 创建环境配置文件

```bash
# 复制示例配置文件
cp env.example .env

# 编辑配置文件
nano .env  # 或者使用其他编辑器
```

### 常用配置项

```env
# 爬虫基础设置
SPIDER_HEADLESS=true          # 无头模式
SPIDER_MAX_PAGES=100         # 最大爬取页数
SPIDER_OUTPUT_FORMAT=all     # 输出格式
SPIDER_OUTPUT_DIR=./data     # 输出目录

# 延迟设置 (秒)
SPIDER_MIN_DELAY=1.0         # 最小延迟
SPIDER_MAX_DELAY=3.0         # 最大延迟

# 日志设置
SPIDER_LOG_LEVEL=INFO        # 日志级别
SPIDER_LOG_FILE=xueyin_spider.log
```

## 常见问题解决

### 1. 虚拟环境激活失败

```bash
# 检查虚拟环境是否存在
ls -la venv/

# 重新创建虚拟环境
rm -rf venv
python3 -m venv venv
source venv/bin/activate
```

### 2. 依赖包安装失败

```bash
# 升级pip
pip install --upgrade pip

# 清理缓存
pip cache purge

# 重新安装
pip install -r requirements.txt
```

### 3. ChromeDriver问题

```bash
# 爬虫会自动下载ChromeDriver
# 如果失败，可以手动安装
pip install webdriver-manager --upgrade

# 或者手动下载ChromeDriver并设置PATH
```

### 4. 权限问题

```bash
# 给脚本添加执行权限
chmod +x *.sh

# 检查目录权限
ls -la
```

## 环境验证

### 运行测试

```bash
# 完整测试
python test_spider.py

# 预期结果: 5/5 测试通过
```

### 试运行爬虫

```bash
# 试运行模式 (不实际爬取)
python run_spider.py --dry-run

# 查看帮助
python run_spider.py --help
```

## 生产环境建议

### 1. 系统配置
- 使用稳定的网络连接
- 配置足够的系统资源
- 设置合理的爬取频率

### 2. 监控和日志
- 启用详细日志记录
- 监控系统资源使用
- 设置错误告警

### 3. 安全考虑
- 定期更新依赖包
- 使用防火墙限制访问
- 遵守网站robots.txt规则

## 环境清理

### 删除虚拟环境

```bash
# 退出虚拟环境
deactivate

# 删除虚拟环境目录
rm -rf venv
```

### 清理缓存

```bash
# 清理pip缓存
pip cache purge

# 清理Python缓存
find . -type d -name "__pycache__" -exec rm -rf {} +
find . -type f -name "*.pyc" -delete
```

## 总结

通过以上步骤，你应该能够成功配置学银在线爬虫的运行环境。如果遇到问题，请：

1. 检查Python版本是否符合要求
2. 确认虚拟环境是否正确激活
3. 查看错误日志获取详细信息
4. 运行测试脚本验证环境

配置完成后，你就可以开始使用爬虫来获取学银在线的课程信息了！
