# 数据库使用说明

## 概述

学银在线课程爬虫现在支持将爬取的数据存储到MySQL数据库中，提供更好的数据管理和查询功能。

## 数据库结构

### 主要数据表

#### 1. courses（课程主表）
- **course_id**: 课程唯一标识
- **course_name**: 课程名称
- **teacher**: 授课教师
- **school**: 开设学校
- **students_count**: 学生数量
- **course_url**: 课程链接
- **description**: 课程描述
- **tags**: 课程标签（JSON格式）
- **status**: 课程状态
- **crawl_status**: 爬取状态

#### 2. course_tags（课程标签表）
- **course_id**: 课程ID
- **tag_name**: 标签名称
- **tag_type**: 标签类型

#### 3. crawl_sessions（爬取会话表）
- **session_id**: 会话唯一标识
- **start_time**: 开始时间
- **end_time**: 结束时间
- **total_pages**: 总页数
- **total_courses**: 总课程数
- **status**: 会话状态

#### 4. crawl_logs（爬取日志表）
- **crawl_session_id**: 爬取会话ID
- **page_number**: 页码
- **page_url**: 页面URL
- **courses_found**: 发现的课程数量
- **courses_extracted**: 成功提取的课程数量
- **status**: 爬取状态

#### 5. schools（学校信息表）
- **school_name**: 学校名称
- **school_type**: 学校类型
- **region**: 所在地区
- **course_count**: 课程数量

#### 6. teachers（教师信息表）
- **teacher_name**: 教师姓名
- **school_id**: 所属学校ID
- **course_count**: 课程数量

## 安装和配置

### 1. 安装依赖包

```bash
pip install pymysql cryptography
```

### 2. 配置数据库连接

#### 方法1：环境变量
```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=xueyin_crawler
```

#### 方法2：配置文件
运行以下命令创建配置文件：
```bash
python database_config.py
```

然后编辑 `database.json` 文件：
```json
{
  "host": "localhost",
  "port": 3306,
  "user": "root",
  "password": "your_password",
  "database": "xueyin_crawler",
  "charset": "utf8mb4"
}
```

### 3. 初始化数据库

```bash
python init_database.py
```

这个脚本会：
- 检查数据库连接
- 创建数据库（如果不存在）
- 创建所有必要的表结构
- 插入示例数据

## 使用方法

### 1. 基本爬取（自动保存到数据库）

```python
from smart_spider import SmartSpider

# 创建爬虫实例（默认启用数据库）
spider = SmartSpider(
    headless=True,
    max_pages=50,
    use_database=True  # 启用数据库存储
)

# 运行爬虫
spider.run()
```

### 2. 只保存到文件（不使用数据库）

```python
spider = SmartSpider(
    headless=True,
    max_pages=50,
    use_database=False  # 禁用数据库存储
)

spider.run()
```

### 3. 查看爬取的数据

#### 使用MySQL客户端
```sql
-- 查看所有课程
SELECT * FROM courses WHERE status = 'active';

-- 按学校统计课程数量
SELECT school, COUNT(*) as course_count 
FROM courses 
WHERE status = 'active' 
GROUP BY school 
ORDER BY course_count DESC;

-- 查看爬取会话
SELECT * FROM crawl_sessions ORDER BY start_time DESC;

-- 查看爬取日志
SELECT * FROM crawl_logs ORDER BY created_at DESC;
```

#### 使用Python查询
```python
from database_config import DatabaseManager

db_manager = DatabaseManager()

# 获取课程总数
total_courses = db_manager.get_course_count()
print(f"总课程数: {total_courses}")

# 搜索课程
courses = db_manager.search_courses("Python", limit=10)
for course in courses:
    print(f"- {course['course_name']} ({course['teacher']})")

# 获取某学校的课程
school_courses = db_manager.get_courses_by_school("清华大学", limit=20)
for course in school_courses:
    print(f"- {course['course_name']}")
```

## 数据管理

### 1. 数据备份

```sql
-- 备份课程数据
mysqldump -u root -p xueyin_crawler courses > courses_backup.sql

-- 备份整个数据库
mysqldump -u root -p xueyin_crawler > xueyin_crawler_backup.sql
```

### 2. 数据清理

```sql
-- 清理已删除的课程
UPDATE courses SET status = 'deleted' WHERE course_url IS NULL OR course_url = '';

-- 清理爬取日志（保留最近30天）
DELETE FROM crawl_logs WHERE created_at < DATE_SUB(NOW(), INTERVAL 30 DAY);

-- 清理失败的爬取会话
DELETE FROM crawl_sessions WHERE status = 'failed' AND created_at < DATE_SUB(NOW(), INTERVAL 7 DAY);
```

### 3. 数据统计

```sql
-- 每日爬取统计
SELECT 
    DATE(created_at) as date,
    COUNT(*) as total_courses,
    COUNT(CASE WHEN DATE(created_at) = DATE(updated_at) THEN 1 END) as new_courses
FROM courses 
WHERE status = 'active'
GROUP BY DATE(created_at)
ORDER BY date DESC;

-- 学校课程统计
SELECT 
    school,
    COUNT(*) as course_count,
    AVG(students_count) as avg_students
FROM courses 
WHERE status = 'active'
GROUP BY school
ORDER BY course_count DESC;
```

## 性能优化

### 1. 索引优化

数据库表已经包含了必要的索引，但你可以根据查询需求添加更多索引：

```sql
-- 为常用查询字段添加索引
CREATE INDEX idx_course_created_at ON courses(created_at);
CREATE INDEX idx_course_updated_at ON courses(updated_at);
CREATE INDEX idx_course_school_teacher ON courses(school, teacher);
```

### 2. 批量操作

对于大量数据插入，使用批量操作：

```python
# 批量插入课程数据
courses_batch = [...]  # 课程数据列表
success_count = db_manager.insert_courses_batch(courses_batch)
```

### 3. 连接池

数据库管理器使用连接池来管理连接，避免频繁创建和销毁连接。

## 故障排除

### 1. 连接失败

**错误**: `Can't connect to MySQL server`
**解决方案**:
- 检查MySQL服务是否运行
- 验证主机地址和端口
- 检查防火墙设置
- 确认用户权限

### 2. 认证失败

**错误**: `Access denied for user`
**解决方案**:
- 检查用户名和密码
- 确认用户有足够的权限
- 检查用户是否允许从当前主机连接

### 3. 字符集问题

**错误**: `Incorrect string value`
**解决方案**:
- 确保数据库使用 `utf8mb4` 字符集
- 检查连接字符串中的字符集设置

### 4. 表不存在

**错误**: `Table doesn't exist`
**解决方案**:
- 运行 `python init_database.py` 创建表结构
- 检查数据库名称是否正确

## 监控和维护

### 1. 定期维护

```sql
-- 更新统计信息
CALL UpdateCourseStatistics();

-- 清理过期数据
DELETE FROM crawl_logs WHERE created_at < DATE_SUB(NOW(), INTERVAL 90 DAY);
```

### 2. 性能监控

```sql
-- 查看表大小
SELECT 
    TABLE_NAME,
    ROUND(((DATA_LENGTH + INDEX_LENGTH) / 1024 / 1024), 2) AS 'Size (MB)'
FROM information_schema.TABLES 
WHERE TABLE_SCHEMA = 'xueyin_crawler';

-- 查看慢查询
SHOW VARIABLES LIKE 'slow_query_log';
SHOW VARIABLES LIKE 'long_query_time';
```

### 3. 备份策略

建议的备份策略：
- **每日备份**: 课程数据表
- **每周备份**: 整个数据库
- **每月备份**: 完整备份 + 日志清理

## 总结

数据库集成为学银在线课程爬虫提供了：
- **数据持久化**: 爬取的数据永久保存
- **数据管理**: 结构化存储和查询
- **爬取监控**: 详细的爬取日志和统计
- **数据分析**: 支持复杂查询和统计
- **数据备份**: 安全的数据备份和恢复

通过合理使用数据库功能，你可以更好地管理和分析爬取的课程数据。
