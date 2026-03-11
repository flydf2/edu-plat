# start.sh 脚本使用说明

## 概述

`start.sh` 是一个功能强大、用户友好的学银在线课程爬虫启动脚本。它自动化了大部分环境配置工作，包括Python环境检查、虚拟环境管理、依赖包安装、ChromeDriver版本检查等，让用户能够专注于爬虫的使用和配置。

## 主要特性

### 🚀 自动化环境管理
- **Python环境检查**: 自动检测Python版本和兼容性
- **虚拟环境管理**: 自动创建、激活和管理虚拟环境
- **依赖包管理**: 自动检查和安装所需的Python包
- **ChromeDriver管理**: 自动检测Chrome版本和ChromeDriver兼容性

### 🎯 智能配置
- **参数解析**: 支持丰富的命令行参数
- **配置验证**: 自动验证配置的有效性
- **环境检查**: 运行前进行全面的环境检查
- **错误处理**: 完善的错误处理和用户提示

### 🧪 测试和验证
- **功能测试**: 集成测试脚本，验证爬虫功能
- **试运行模式**: 支持试运行，不实际爬取数据
- **快速测试**: 运行时的快速功能验证

## 使用方法

### 基本语法

```bash
./start.sh [选项]
```

### 常用选项

| 选项 | 说明 | 示例 |
|------|------|------|
| `-h, --help` | 显示帮助信息 | `./start.sh --help` |
| `--version` | 显示版本信息 | `./start.sh --version` |
| `-d, --dry-run` | 试运行模式 | `./start.sh -d` |
| `-t, --test` | 运行测试后退出 | `./start.sh -t` |
| `-p, --max-pages NUM` | 设置最大页数 | `./start.sh -p 50` |
| `-o, --output FORMAT` | 设置输出格式 | `./start.sh -o json` |
| `-v, --verbose` | 详细输出模式 | `./start.sh -v` |
| `--fix-chrome` | 修复ChromeDriver问题 | `./start.sh --fix-chrome` |

### 使用示例

#### 1. 查看帮助信息
```bash
./start.sh --help
```

#### 2. 查看版本信息
```bash
./start.sh --version
```

#### 3. 试运行模式（推荐首次使用）
```bash
./start.sh -d
```

#### 4. 运行功能测试
```bash
./start.sh -t
```

#### 5. 限制爬取页数
```bash
./start.sh -p 20
```

#### 6. 只输出JSON格式
```bash
./start.sh -o json
```

#### 7. 修复ChromeDriver问题
```bash
./start.sh --fix-chrome
```

#### 8. 组合使用
```bash
# 试运行，限制50页，输出JSON格式
./start.sh -d -p 50 -o json

# 详细模式，限制100页
./start.sh -v -p 100
```

## 环境管理

### 虚拟环境

脚本会自动管理Python虚拟环境：

```bash
# 激活虚拟环境（手动方式）
source activate_venv.sh

# 退出虚拟环境
deactivate
```

### ChromeDriver管理

脚本会自动检测Chrome浏览器版本并检查ChromeDriver兼容性：

```bash
# 检查ChromeDriver状态
./start.sh --fix-chrome

# 自动清理和重新安装
# 脚本会自动处理版本不匹配问题
```

## 工作流程

### 1. 环境检查阶段
- ✅ 检查Python环境
- ✅ 检查虚拟环境
- ✅ 检查依赖包
- ✅ 检查ChromeDriver版本
- ✅ 创建必要目录

### 2. 测试阶段（可选）
- 🧪 运行快速功能测试
- 🧪 验证爬虫基本功能

### 3. 执行阶段
- 🚀 构建爬虫命令
- 🚀 执行爬虫程序
- 🚀 监控运行状态

### 4. 完成阶段
- 🎉 显示运行结果
- 📁 显示输出文件信息
- 💡 提供故障排除建议

## 故障排除

### 常见问题

#### 1. ChromeDriver版本不匹配
```bash
# 自动修复
./start.sh --fix-chrome

# 手动清理缓存
rm -rf ~/.wdm
```

#### 2. 依赖包安装失败
```bash
# 重新安装依赖
pip install --upgrade -r requirements.txt

# 清理pip缓存
pip cache purge
```

#### 3. 虚拟环境问题
```bash
# 重新创建虚拟环境
rm -rf venv
python3 -m venv venv
source venv/bin/activate
```

#### 4. 权限问题
```bash
# 添加执行权限
chmod +x start.sh
chmod +x activate_venv.sh
```

### 调试模式

使用详细模式获取更多信息：

```bash
./start.sh -v -d
```

## 高级用法

### 自定义配置

创建 `.env` 文件来自定义配置：

```env
SPIDER_HEADLESS=false
SPIDER_MAX_PAGES=50
SPIDER_OUTPUT_FORMAT=json
SPIDER_LOG_LEVEL=DEBUG
```

### 批量操作

可以创建脚本来批量运行不同的配置：

```bash
#!/bin/bash
# 批量运行脚本

# 测试模式
./start.sh -t

# 小规模爬取
./start.sh -p 10 -o json

# 大规模爬取
./start.sh -p 100 -o all
```

### 定时任务

使用cron来定时运行爬虫：

```bash
# 编辑crontab
crontab -e

# 每天凌晨2点运行
0 2 * * * cd /path/to/pyspider && ./start.sh -p 50
```

## 最佳实践

### 1. 首次使用
```bash
# 1. 查看帮助
./start.sh --help

# 2. 运行测试
./start.sh -t

# 3. 试运行
./start.sh -d

# 4. 小规模爬取
./start.sh -p 5
```

### 2. 生产环境
```bash
# 1. 设置合理的页数限制
./start.sh -p 100

# 2. 使用无头模式（默认）
./start.sh

# 3. 监控日志文件
tail -f logs/xueyin_spider.log
```

### 3. 开发调试
```bash
# 1. 显示浏览器窗口
./start.sh --headless false

# 2. 详细日志
./start.sh -v

# 3. 限制页数快速测试
./start.sh -p 1 -v
```

## 注意事项

### 1. 系统要求
- Python 3.7+
- Chrome浏览器
- 足够的磁盘空间（至少500MB）
- 稳定的网络连接

### 2. 使用限制
- 遵守网站robots.txt规则
- 设置合理的爬取频率
- 仅用于学习和研究目的

### 3. 资源管理
- 监控内存和CPU使用
- 定期清理日志文件
- 备份重要的爬取数据

## 总结

`start.sh` 脚本是一个功能强大、用户友好的爬虫启动工具。它自动化了大部分环境配置工作，让用户能够专注于爬虫的使用和配置。通过合理使用各种选项，可以满足从开发测试到生产运行的各种需求。

脚本的设计遵循了"开箱即用"的原则，同时提供了丰富的自定义选项，适合不同技术水平的用户使用。无论是初学者还是经验丰富的开发者，都能通过这个脚本快速启动和管理学银在线课程爬虫。
