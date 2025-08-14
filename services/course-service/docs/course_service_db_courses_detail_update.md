# Course Service 数据库 Courses 表更新记录

## 更新概述
本次更新为 course_service.courses 表添加了一个新字段 `detail`，用于存储课程的详细描述信息。

## 变更详情

### 新增字段

| 字段名 | 类型 | 约束 | 默认值 | 说明 |
|--------|------|------|--------|------|
| `detail` | TEXT | NULL | - | 课程详细描述，支持长文本内容 |

### 字段位置
- `detail` 字段添加在 `description` 字段之后，`cover_image` 字段之前

## SQL 变更语句

```sql
ALTER TABLE course_service.courses 
ADD COLUMN detail TEXT NULL AFTER description;
```

## 变更影响

### 1. 向后兼容性
- 新字段允许NULL值，现有数据不受影响
- 现有应用程序无需立即修改
- 可以逐步迁移现有数据

### 2. 数据完整性
- 使用TEXT类型支持长文本内容
- 允许NULL值提供灵活性

### 3. 与模型同步
- 数据库变更与Go模型结构保持一致
- GORM标签已正确配置为`gorm:"type:text"`

## 使用示例

### 插入新课程
```sql
INSERT INTO courses (
    title, 
    description, 
    detail, 
    cover_image, 
    price, 
    original_price, 
    category_id, 
    teacher_id, 
    level, 
    duration, 
    status
) 
VALUES (
    'Go语言基础课程',
    'Go语言入门课程，适合零基础学习者',
    '本课程将带你从零开始学习Go语言，包括基础语法、并发编程、Web开发等核心内容。适合编程初学者和想要学习Go语言的开发者。课程内容包括：
    1. Go语言环境搭建
    2. 基础语法学习
    3. 函数和结构体
    4. 并发编程基础
    5. Web开发入门
    6. 项目实战演练',
    'https://example.com/cover.jpg',
    99.00,
    199.00,
    1,
    1001,
    '初级',
    360,
    'published'
);
```

### 更新现有课程详情
```sql
-- 为现有课程添加详情
UPDATE courses 
SET detail = '详细的课程介绍内容...' 
WHERE id = 1;

-- 查询包含详情的课程
SELECT id, title, description, detail, cover_image, price 
FROM courses 
WHERE status = 'published';
```

## 验证变更

可以通过以下SQL验证变更是否成功：

```sql
-- 查看表结构
DESCRIBE course_service.courses;

-- 或者查看完整建表语句
SHOW CREATE TABLE course_service.courses;

-- 验证新字段可以正常使用
SELECT id, title, description, detail FROM course_service.courses LIMIT 1;
```

## 注意事项

1. **现有数据兼容性**: 现有课程记录的detail字段将为NULL，可以逐步填充
2. **API更新**: 确保相关的API接口支持新的detail字段
3. **前端适配**: 前端界面需要为detail字段提供展示和编辑功能
4. **性能考虑**: TEXT类型适合存储长文本，但注意查询性能
5. **数据迁移**: 如有需要，可以编写脚本将现有description中的部分内容迁移到detail字段

## 相关更新

此数据库变更与以下更新同步进行：
- Go模型结构更新
- API文档更新
- 前端界面适配

---
最后更新时间：2024-01-15