# 学银在线课程爬虫

这是一个用于爬取 [学银在线](https://www.xueyinonline.com/mooc/courselist) 课程信息的Python爬虫。

## 功能特性

- 🚀 **异步爬取**: 支持异步HTTP请求，提高爬取效率
- 🕷️ **智能解析**: 使用多种选择器策略，自动适应页面结构
- 🎭 **反爬虫**: 内置反检测机制，随机延迟和User-Agent
- 📊 **多格式输出**: 支持JSON、CSV、Excel等多种输出格式
- ⚙️ **灵活配置**: 支持环境变量和命令行参数配置
- 📝 **详细日志**: 完整的日志记录和错误追踪
- 🔄 **分页支持**: 自动处理分页，支持设置最大页数限制

## 爬取的课程信息

- 课程ID和名称
- 课程类型（学银慕课、国家级金课、省级金课）
- 层次（研究生、本科、高职、中职）
- 学科分类
- 教师信息
- 学校信息
- 学生数量
- 课程链接和封面图片
- 课程描述和时长
- 价格信息
- 标签信息
- 创建和更新时间

## 安装依赖

```bash
# 安装Python依赖包
pip install -r requirements.txt

# 或者使用conda
conda install --file requirements.txt
```

## 快速开始

### 1. 基本使用

```bash
# 使用默认配置运行爬虫
python run_spider.py

# 限制最大页数
python run_spider.py --max-pages 50

# 只输出JSON格式
python run_spider.py --output json

# 显示浏览器窗口（调试用）
python run_spider.py --headless false
```

### 2. 高级配置

```bash
# 自定义输出目录
python run_spider.py --output-dir ./my_data

# 设置延迟时间
python run_spider.py --min-delay 2.0 --max-delay 5.0

# 设置日志级别
python run_spider.py --log-level DEBUG

# 试运行模式（不实际爬取）
python run_spider.py --dry-run
```

### 3. 环境变量配置

复制 `env.example` 为 `.env` 并修改配置：

```bash
cp env.example .env
```

编辑 `.env` 文件：

```env
# 爬虫基础设置
SPIDER_HEADLESS=true
SPIDER_MAX_PAGES=100
SPIDER_OUTPUT_FORMAT=all
SPIDER_OUTPUT_DIR=./data

# 延迟设置
SPIDER_MIN_DELAY=1.0
SPIDER_MAX_DELAY=3.0

# 日志设置
SPIDER_LOG_LEVEL=INFO
```

## 配置选项

### 命令行参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--headless` | 是否使用无头模式 | true |
| `--max-pages` | 最大爬取页数 | 100 |
| `--output` | 输出格式 (json/csv/excel/all) | all |
| `--wait-timeout` | 页面等待超时时间(秒) | 15 |
| `--output-dir` | 输出目录 | ./data |
| `--min-delay` | 最小延迟时间(秒) | 1.0 |
| `--max-delay` | 最大延迟时间(秒) | 3.0 |
| `--log-level` | 日志级别 | INFO |
| `--dry-run` | 试运行模式 | false |

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `SPIDER_HEADLESS` | 无头模式 | true |
| `SPIDER_MAX_PAGES` | 最大页数 | 100 |
| `SPIDER_OUTPUT_FORMAT` | 输出格式 | all |
| `SPIDER_OUTPUT_DIR` | 输出目录 | ./data |
| `SPIDER_MIN_DELAY` | 最小延迟 | 1.0 |
| `SPIDER_MAX_DELAY` | 最大延迟 | 3.0 |
| `SPIDER_LOG_LEVEL` | 日志级别 | INFO |

## 输出文件

爬虫会在指定的输出目录中生成以下文件：

- `xueyin_courses_YYYYMMDD_HHMMSS.json` - JSON格式的课程数据
- `xueyin_courses_YYYYMMDD_HHMMSS.csv` - CSV格式的课程数据
- `xueyin_courses_YYYYMMDD_HHMMSS.xlsx` - Excel格式的课程数据
- `xueyin_spider.log` - 爬虫运行日志

## 课程数据结构

```json
{
  "course_id": "课程ID",
  "course_name": "课程名称",
  "course_type": "课程类型",
  "level": "层次",
  "subject": "学科",
  "teacher": "教师",
  "school": "学校",
  "students_count": 1234,
  "course_url": "课程链接",
  "cover_image": "封面图片",
  "description": "课程描述",
  "duration": "课程时长",
  "price": "价格",
  "tags": ["标签1", "标签2"],
  "created_at": "2024-01-01 12:00:00",
  "updated_at": "2024-01-01 12:00:00"
}
```

## 注意事项

1. **反爬虫机制**: 爬虫内置了反检测机制，但仍建议合理设置延迟时间
2. **网络环境**: 确保网络连接稳定，建议使用稳定的网络环境
3. **浏览器驱动**: 爬虫会自动下载ChromeDriver，确保系统已安装Chrome浏览器
4. **资源占用**: 爬取大量页面时会占用较多内存和CPU资源
5. **法律合规**: 请遵守网站的robots.txt和使用条款，合理使用爬虫

## 故障排除

### 常见问题

1. **ChromeDriver下载失败**
   - 检查网络连接
   - 手动下载ChromeDriver并设置PATH

2. **页面加载超时**
   - 增加 `--wait-timeout` 参数值
   - 检查网络速度

3. **找不到课程元素**
   - 网站结构可能已更新
   - 检查选择器配置

4. **内存不足**
   - 减少 `--max-pages` 参数值
   - 分批运行爬虫

### 调试模式

```bash
# 显示浏览器窗口进行调试
python run_spider.py --headless false --log-level DEBUG

# 试运行模式
python run_spider.py --dry-run
```

## 开发说明

### 项目结构

```
pyspider/
├── requirements.txt          # 依赖包列表
├── config.py                # 配置文件
├── smart_spider.py          # 智能爬虫主类
├── xueyin_spider.py         # 基础爬虫类
├── run_spider.py            # 启动脚本
├── env.example              # 环境变量示例
├── README.md                # 说明文档
└── data/                    # 输出目录
```

### 扩展开发

1. **添加新的选择器**: 在 `config.py` 中的 `SELECTORS` 字典添加
2. **自定义数据提取**: 修改 `extract_course_info_from_element` 方法
3. **添加新的输出格式**: 在爬虫类中添加新的保存方法
4. **集成数据库**: 在 `save_to_*` 方法中添加数据库存储逻辑

## 许可证

本项目仅供学习和研究使用，请遵守相关法律法规和网站使用条款。

## 贡献

欢迎提交Issue和Pull Request来改进这个爬虫项目。

## 更新日志

### v1.0.0
- 初始版本发布
- 支持基本的课程信息爬取
- 支持多种输出格式
- 内置反爬虫机制
