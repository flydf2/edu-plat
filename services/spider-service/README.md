# Spider Service

家教平台数据爬虫服务

## 功能特性

1. **多平台支持**: 支持易教网等家教平台
2. **智能去重**: 避免重复抓取相同数据
3. **可配置性**: 通过配置文件轻松切换平台和调整参数
4. **并发控制**: 支持多协程并发爬取，提高效率
5. **数据持久化**: 自动保存到MySQL数据库

## 快速开始

### 1. 环境要求

- Go 1.21+
- MySQL 5.7+

### 2. 安装依赖

```bash
cd services/spider-service
go mod tidy
```

### 3. 配置数据库

创建MySQL数据库：

```sql
CREATE DATABASE spider_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. 配置环境变量

复制环境变量文件并修改配置：

```bash
cp env.example .env
# 编辑 .env 文件，修改数据库连接信息
```

### 5. 运行服务

```bash
go run main.go
```

## 配置说明

### 数据库配置

- `DB_HOST`: 数据库主机地址
- `DB_PORT`: 数据库端口
- `DB_USERNAME`: 数据库用户名
- `DB_PASSWORD`: 数据库密码
- `DB_DATABASE`: 数据库名称

### 平台配置

- `PLATFORM_NAME`: 平台名称 (eduease)
- `PLATFORM_URL`: 平台列表页URL

### 爬虫配置

- `MAX_CONCURRENCY`: 最大并发数
- `DELAY`: 请求间隔(毫秒)
- `MAX_PAGES`: 最大爬取页数

## 平台扩展

要添加新的平台支持，需要实现 `Platform` 接口：

```go
type Platform interface {
    GetListURLs(baseURL string, maxPages int) []string
    ParseListPage(html string) ([]string, error)
    ParseDetailPage(html string, url string) (*database.Teacher, error)
    GetName() string
}
```

然后在 `main.go` 中添加平台选择逻辑。

## 数据库表结构

### teachers 表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint | 主键ID |
| platform_id | string | 平台ID |
| platform | string | 平台名称 |
| name | string | 教师姓名 |
| gender | string | 性别 |
| university | string | 毕业院校 |
| major | string | 专业 |
| teacher_type | string | 教师类型 |
| subjects | text | 教授科目 |
| experience | text | 教学经验 |
| salary | string | 薪资要求 |
| location | string | 授课地点 |
| description | text | 详细描述 |
| contact | string | 联系方式 |
| url | string | 详情页URL |
| created_at | int64 | 创建时间 |
| updated_at | int64 | 更新时间 |

## 注意事项

1. 请遵守网站的robots.txt规则
2. 合理设置请求间隔，避免对目标网站造成压力
3. 定期检查网站结构变化，及时更新解析规则
4. 建议在测试环境中先验证功能

## 许可证

MIT License
