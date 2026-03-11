# 爬虫服务使用说明

## 快速开始

### 1. 环境准备

确保你的系统已安装：
- Go 1.21+ (用于本地开发)
- Docker & Docker Compose (推荐)
- MySQL 5.7+ (如果本地运行)

### 2. 克隆项目

```bash
cd services/spider-service
```

### 3. 启动服务

#### 方式一：使用快速启动脚本（推荐）

```bash
./quick-start.sh
```

脚本会自动：
- 检查环境
- 启动MySQL服务
- 创建配置文件
- 选择运行方式

#### 方式二：Docker方式

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f spider-service
```

#### 方式三：本地Go环境

```bash
# 安装依赖
go mod tidy

# 创建环境配置
cp env.example .env
# 编辑 .env 文件，修改数据库连接信息

# 运行服务
go run main.go
```

## 配置说明

### 环境变量配置

复制并编辑环境配置文件：

```bash
cp env.example .env
```

主要配置项：

```bash
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USERNAME=root
DB_PASSWORD=12345678
DB_DATABASE=spider_service

# 平台配置
PLATFORM_NAME=eduease
PLATFORM_URL=https://www.eduease.com/jiajiao.php?&nowpage=1

# 爬虫配置
MAX_CONCURRENCY=5      # 最大并发数
DELAY=1000             # 请求间隔(毫秒)
MAX_PAGES=10           # 最大爬取页数
```

### YAML配置文件

编辑 `configs/config.yaml` 文件：

```yaml
database:
  host: "localhost"
  port: 3306
  username: "root"
  password: "12345678"
  database: "spider_service"

platform:
  name: "eduease"
  url: "https://www.eduease.com/jiajiao.php?&nowpage=1"

spider:
  max_concurrency: 5
  delay: 1000
  max_pages: 10
```

## 运行和监控

### 1. 启动爬虫

```bash
# 使用Makefile
make dev

# 或直接运行
go run main.go
```

### 2. 查看日志

```bash
# 如果使用Docker
docker-compose logs -f spider-service

# 本地运行时查看控制台输出
```

### 3. 监控数据库

访问数据库管理界面：
- URL: http://localhost:8080
- 服务器: mysql
- 用户名: root
- 密码: 12345678
- 数据库: spider_service

### 4. 查看爬取结果

```sql
-- 查看教师总数
SELECT COUNT(*) FROM teachers;

-- 查看各平台数据统计
SELECT platform, COUNT(*) as count FROM teachers GROUP BY platform;

-- 查看最新爬取的数据
SELECT * FROM teachers ORDER BY created_at DESC LIMIT 10;
```

## 常用命令

### Makefile命令

```bash
make help          # 查看所有可用命令
make deps          # 安装依赖
make build         # 构建项目
make test          # 运行测试
make clean         # 清理构建文件
make db-init       # 初始化数据库
```

### Docker命令

```bash
# 启动服务
docker-compose up -d

# 停止服务
docker-compose down

# 重启服务
docker-compose restart

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f

# 进入容器
docker-compose exec spider-service sh
```

### 数据库操作

```bash
# 连接数据库
mysql -h localhost -u root -p12345678 spider_service

# 备份数据
mysqldump -h localhost -u root -p12345678 spider_service > backup.sql

# 恢复数据
mysql -h localhost -u root -p12345678 spider_service < backup.sql
```

## 故障排除

### 1. 常见问题

#### 数据库连接失败
```bash
# 检查MySQL服务状态
sudo systemctl status mysql

# 检查端口是否开放
netstat -tlnp | grep 3306

# 检查防火墙设置
sudo ufw status
```

#### 爬虫无法启动
```bash
# 检查配置文件
cat .env

# 检查依赖
go mod tidy

# 查看详细错误信息
go run main.go
```

#### 数据爬取失败
```bash
# 检查网络连接
curl -I https://www.eduease.com

# 检查选择器配置
cat configs/config.yaml

# 查看爬取日志
tail -f logs/spider.log
```

### 2. 调试模式

启用详细日志：

```bash
# 设置环境变量
export LOG_LEVEL=debug

# 运行服务
go run main.go
```

### 3. 性能调优

```bash
# 调整并发数
export MAX_CONCURRENCY=10

# 调整请求间隔
export DELAY=500

# 调整最大页数
export MAX_PAGES=20
```

## 扩展开发

### 1. 添加新平台

1. 实现Platform接口
2. 在main.go中添加平台选择
3. 更新配置文件

### 2. 修改数据模型

1. 编辑 `internal/database/database.go`
2. 运行数据库迁移
3. 更新解析逻辑

### 3. 自定义选择器

1. 编辑 `configs/config.yaml`
2. 更新平台实现代码
3. 测试解析效果

## 维护和更新

### 1. 定期维护

- 检查网站结构变化
- 更新CSS选择器
- 清理过期数据
- 监控爬取成功率

### 2. 数据备份

```bash
# 创建备份脚本
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
mysqldump -h localhost -u root -p12345678 spider_service > backup_${DATE}.sql
```

### 3. 日志轮转

```bash
# 使用logrotate管理日志
/var/log/spider-service/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 644 spider spider
}
```

## 技术支持

如果遇到问题，请：

1. 查看日志文件
2. 检查配置文件
3. 运行测试脚本
4. 查看架构文档
5. 提交Issue到项目仓库
