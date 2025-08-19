# Course Service 数据库 Lessons 表更新记录

## 更新概述
本次更新为 course_service.lessons 表添加了三个新字段，以支持多种类型的课时内容。

## 变更详情

### 新增字段

| 字段名 | 类型 | 约束 | 默认值 | 说明 |
|--------|------|------|--------|------|
| `type` | ENUM('video','document','quiz') | NOT NULL | 'video' | 课时类型：视频、文档、测验 |
| `document_url` | VARCHAR(255) | NULL | - | 文档URL，用于文档类型课时 |
| `content` | TEXT | NULL | - | 测试内容，用于测验类型课时 |

### 字段位置
- `type` 字段添加在 `description` 字段之后
- `document_url` 字段添加在 `video_url` 字段之后
- `content` 字段添加在 `document_url` 字段之后

## SQL 变更语句

```sql
ALTER TABLE course_service.lessons 
ADD COLUMN type ENUM('video', 'document', 'quiz') NOT NULL DEFAULT 'video' AFTER description, 
ADD COLUMN document_url VARCHAR(255) NULL AFTER video_url, 
ADD COLUMN content TEXT NULL AFTER document_url;
```

## 变更影响

### 1. 向后兼容性
- 所有新字段都有合适的默认值（type='video'）
- 现有数据不受影响
- 现有应用程序无需立即修改

### 2. 数据完整性
- type字段使用ENUM确保数据有效性
- document_url和content字段允许NULL，提供灵活性

### 3. 与模型同步
- 数据库变更与Go模型结构保持一致
- GORM标签已正确配置枚举类型

## 使用示例

### 插入新课时
```sql
-- 视频类型课时
INSERT INTO lessons (chapter_id, title, description, type, video_url, duration, sort_order, is_free) 
VALUES (1, 'Go语言简介', 'Go语言基础介绍', 'video', 'https://example.com/video.mp4', 600, 1, true);

-- 文档类型课时
INSERT INTO lessons (chapter_id, title, description, type, document_url, content, sort_order, is_free) 
VALUES (1, 'Go语言文档', '官方文档指南', 'document', 'https://example.com/docs.pdf', 'Go语言官方文档链接', 2, true);

-- 测验类型课时
INSERT INTO lessons (chapter_id, title, description, type, content, duration, sort_order, is_free) 
VALUES (1, 'Go语言测验', '基础知识测试', 'quiz', '{"questions":[]}', 30, 3, false);
```

### 查询不同类型课时
```sql
-- 获取所有视频课时
SELECT * FROM lessons WHERE type = 'video';

-- 获取所有文档课时
SELECT * FROM lessons WHERE type = 'document';

-- 获取所有测验课时
SELECT * FROM lessons WHERE type = 'quiz';
```

## 验证变更

可以通过以下SQL验证变更是否成功：

```sql
DESCRIBE course_service.lessons;

-- 或者查看表结构
SHOW CREATE TABLE course_service.lessons;
```

## 注意事项

1. 确保应用程序中的Go模型已同步更新
2. 前端界面需要根据新字段进行相应调整
3. 测试现有功能是否正常工作
4. 备份数据（虽然此变更风险较低）

---
最后更新时间：2024-01-15