# 🕷️ 完整数据爬取指南

## 🎯 目标

抓取易教网的所有教师信息，建立完整的数据库。

## 🚀 快速开始

### 方法一：使用管理脚本（推荐）

```bash
# 1. 后台启动爬虫
./spider_manager.sh start-bg

# 2. 查看状态
./spider_manager.sh status

# 3. 查看日志
./spider_manager.sh logs

# 4. 实时监控
./spider_manager.sh monitor

# 5. 停止爬虫
./spider_manager.sh stop

# 6. 查看统计
./spider_manager.sh stats
```

### 方法二：直接运行脚本

```bash
# 1. 抓取全部数据（前台）
./crawl_all.sh

# 2. 后台运行
./crawl_background.sh
```

### 方法三：手动配置运行

```bash
# 1. 使用完整爬取配置
cp env.full_crawl .env

# 2. 运行爬虫
go run main.go
```

## ⚙️ 配置说明

### 完整爬取配置 (env.full_crawl)

```bash
# 爬取配置
MAX_PAGES=100                    # 最大爬取页数
DELAY_BETWEEN_PAGES=3            # 页面间延迟(秒)
DELAY_BETWEEN_TEACHERS=2         # 教师间延迟(秒)
MAX_RETRIES=3                    # 最大重试次数
```

### 自定义配置

你可以修改 `env.full_crawl` 文件来调整爬取参数：

```bash
# 更激进的爬取（更快但可能被反爬）
MAX_PAGES=200
DELAY_BETWEEN_PAGES=1
DELAY_BETWEEN_TEACHERS=1

# 更保守的爬取（更慢但更安全）
MAX_PAGES=50
DELAY_BETWEEN_PAGES=5
DELAY_BETWEEN_TEACHERS=3
```

## 📊 爬取策略

### 1. 分页爬取
- 从第1页开始，逐页爬取
- 每页约20个教师信息
- 自动检测最后一页

### 2. 智能去重
- 基于URL去重，避免重复爬取
- 已存在的教师信息会被跳过
- 支持断点续爬

### 3. 错误处理
- 网络失败自动重试
- 单页失败不影响其他页面
- 详细的错误日志记录

### 4. 请求控制
- 页面间延迟：3秒
- 教师间延迟：2秒
- 可配置的重试次数

## ⏰ 时间估算

### 保守估算
- 每页20个教师
- 100页 = 2000个教师
- 总延迟时间：约2-3小时
- 实际爬取时间：约4-6小时

### 激进估算
- 每页20个教师
- 200页 = 4000个教师
- 总延迟时间：约1-2小时
- 实际爬取时间：约2-3小时

## 🔍 监控和调试

### 实时监控
```bash
# 查看爬虫状态
./spider_manager.sh status

# 实时监控日志
./spider_manager.sh monitor

# 查看最新日志
./spider_manager.sh logs
```

### 数据库监控
```bash
# 查看统计信息
./spider_manager.sh stats

# 手动查询数据库
mysql -u root -p12345678 spider_service -e "
SELECT 
    COUNT(*) as total_teachers,
    COUNT(CASE WHEN gender = '男' THEN 1 END) as male_count,
    COUNT(CASE WHEN gender = '女' THEN 1 END) as female_count
FROM teachers;
"
```

## 🛡️ 反爬虫策略

### 1. 请求头伪装
- 使用真实浏览器User-Agent
- 设置合理的Accept头
- 支持中文语言

### 2. 请求频率控制
- 页面间延迟：3秒
- 教师间延迟：2秒
- 可配置的延迟参数

### 3. 错误重试
- 网络失败自动重试
- 最大重试次数：3次
- 指数退避策略

## 📁 文件结构

```
spider-service/
├── main.go                 # 主爬虫程序
├── spider_config.go        # 配置管理
├── env.full_crawl          # 完整爬取配置
├── crawl_all.sh            # 前台爬取脚本
├── crawl_background.sh     # 后台爬取脚本
├── spider_manager.sh       # 爬虫管理脚本
├── logs/                   # 日志目录
└── README.md               # 项目说明
```

## 🚨 注意事项

### 1. 法律合规
- 遵守网站的robots.txt
- 合理控制请求频率
- 仅用于学习和研究目的

### 2. 系统资源
- 确保有足够的磁盘空间
- 监控内存和CPU使用
- 建议在服务器上运行

### 3. 网络环境
- 稳定的网络连接
- 避免频繁的IP变化
- 考虑使用代理（如需要）

## 🔧 故障排除

### 常见问题

#### 1. 爬虫无法启动
```bash
# 检查Go环境
go version

# 检查依赖
go mod tidy

# 检查配置文件
cat .env
```

#### 2. 数据库连接失败
```bash
# 检查MySQL服务
mysql -u root -p12345678 -e "SELECT 1;"

# 检查数据库是否存在
mysql -u root -p12345678 -e "SHOW DATABASES;"
```

#### 3. 爬取速度过慢
```bash
# 减少延迟时间
export DELAY_BETWEEN_PAGES=1
export DELAY_BETWEEN_TEACHERS=1

# 重新启动爬虫
./spider_manager.sh stop
./spider_manager.sh start-bg
```

#### 4. 内存使用过高
```bash
# 查看进程状态
./spider_manager.sh status

# 重启爬虫
./spider_manager.sh stop
./spider_manager.sh start-bg
```

## 📈 性能优化

### 1. 并发优化
- 当前版本：单线程顺序爬取
- 未来版本：支持多协程并发
- 可配置的并发数量

### 2. 内存优化
- 及时释放HTML内容
- 批量数据库操作
- 定期垃圾回收

### 3. 网络优化
- 连接池复用
- 请求超时设置
- 自动重试机制

## 🎉 成功案例

### 测试运行结果
- ✅ 成功爬取列表页
- ✅ 发现62个教师详情页
- ✅ 成功保存3条教师记录
- ✅ 数据库连接正常
- ✅ 去重机制工作正常

### 预期完整结果
- 📄 爬取页数：50-200页
- 👨‍🏫 教师数量：1000-4000人
- 💾 数据完整性：>95%
- ⏱️ 总耗时：2-6小时

## 🔮 未来计划

### 短期优化
1. **多协程支持**：提高爬取速度
2. **智能解析**：使用goquery提高准确性
3. **数据验证**：增加数据质量检查

### 长期规划
1. **分布式爬取**：支持多实例部署
2. **Web管理界面**：可视化监控和控制
3. **多平台支持**：扩展到其他家教平台

---

**🎯 现在就开始抓取全部数据吧！**

```bash
# 推荐使用管理脚本
./spider_manager.sh start-bg

# 然后监控进度
./spider_manager.sh monitor
```
