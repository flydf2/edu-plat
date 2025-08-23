# 评论服务数据库迁移记录

## 迁移概述

**迁移时间**: 2024年12月21日  
**迁移目的**: 扩展评论服务支持通用对象评论功能  
**数据库名称**: comment_service  
**影响表**: comment_service_comments, comment_service_rating_summaries  

## 迁移详情

### 1. 评论表 (comment_service_comments) 修改

#### 新增字段
```sql
-- 添加对象类型字段
ALTER TABLE comment_service.comment_service_comments 
ADD COLUMN object_type VARCHAR(50) NOT NULL DEFAULT 'course' AFTER id;

-- 添加对象ID字段
ALTER TABLE comment_service.comment_service_comments 
ADD COLUMN object_id BIGINT UNSIGNED NOT NULL DEFAULT 0 AFTER object_type;
```

#### 新增索引
```sql
-- 添加复合索引
ALTER TABLE comment_service.comment_service_comments 
ADD INDEX idx_object_type_id (object_type, object_id);
```

### 2. 评分汇总表 (comment_service_rating_summaries) 修改

#### 新增字段
```sql
-- 添加对象类型字段
ALTER TABLE comment_service.comment_service_rating_summaries 
ADD COLUMN object_type VARCHAR(50) NOT NULL DEFAULT 'course' AFTER id;

-- 添加对象ID字段
ALTER TABLE comment_service.comment_service_rating_summaries 
ADD COLUMN object_id BIGINT UNSIGNED NOT NULL DEFAULT 0 AFTER object_type;
```

#### 新增索引
```sql
-- 添加唯一复合索引
ALTER TABLE comment_service.comment_service_rating_summaries 
ADD UNIQUE INDEX idx_object_type_id (object_type, object_id);
```

### 3. 数据迁移

#### 更新现有评论数据
```sql
-- 将现有课程评论的object_type设置为'course'，object_id设置为course_id
UPDATE comment_service.comment_service_comments 
SET object_type = 'course', object_id = course_id 
WHERE object_type = 'course' AND object_id = 0;
-- 影响行数: 1092
```

#### 更新现有评分汇总数据
```sql
-- 将现有课程评分汇总的object_type设置为'course'，object_id设置为course_id
UPDATE comment_service.comment_service_rating_summaries 
SET object_type = 'course', object_id = course_id 
WHERE object_type = 'course' AND object_id = 0;
-- 影响行数: 1013
```

## 迁移后的表结构

### comment_service_comments 表结构
```sql
+-------------+------------------+------+-----+---------+----------------+
| Field       | Type             | Null | Key | Default | Extra          |
+-------------+------------------+------+-----+---------+----------------+
| id          | bigint unsigned  | NO   | PRI | NULL    | auto_increment |
| object_type | varchar(50)      | NO   | MUL | course  |                |
| object_id   | bigint unsigned  | NO   |     | 0       |                |
| course_id   | bigint unsigned  | NO   | MUL | NULL    |                |
| user_id     | bigint unsigned  | NO   | MUL | NULL    |                |
| parent_id   | bigint unsigned  | NO   | MUL | 0       |                |
| content     | text             | NO   |     | NULL    |                |
| rating      | decimal(3,2)     | NO   |     | NULL    |                |
| created_at  | datetime(3)      | YES  | MUL | NULL    |                |
| updated_at  | datetime(3)      | YES  |     | NULL    |                |
| deleted_at  | datetime(3)      | YES  | MUL | NULL    |                |
| depth       | int              | NO   |     | 0       |                |
+-------------+------------------+------+-----+---------+----------------+
```

### comment_service_rating_summaries 表结构
```sql
+-------------+------------------+------+-----+---------+----------------+
| Field       | Type             | Null | Key | Default | Extra          |
+-------------+------------------+------+-----+---------+----------------+
| id          | bigint unsigned  | NO   | PRI | NULL    | auto_increment |
| object_type | varchar(50)      | NO   | MUL | course  |                |
| object_id   | bigint unsigned  | NO   |     | 0       |                |
| course_id   | bigint unsigned  | NO   | UNI | NULL    |                |
| average     | decimal(3,2)     | NO   |     | NULL    |                |
| count       | int              | NO   |     | NULL    |                |
| five_star   | int              | NO   |     | 0       |                |
| four_star   | int              | NO   |     | 0       |                |
| three_star  | int              | NO   |     | 0       |                |
| two_star    | int              | NO   |     | 0       |                |
| one_star    | int              | NO   |     | 0       |                |
| updated_at  | datetime(3)      | YES  | MUL | NULL    |                |
+-------------+------------------+------+-----+---------+----------------+
```

## 索引信息

### comment_service_comments 表索引
- `PRIMARY` (id)
- `idx_course_id` (course_id)
- `idx_user_id` (user_id)
- `idx_parent_id` (parent_id)
- `idx_comments_created_at` (created_at)
- `idx_comments_deleted_at` (deleted_at)
- `idx_object_type_id` (object_type, object_id) - **新增**

### comment_service_rating_summaries 表索引
- `PRIMARY` (id)
- `idx_course_id` (course_id) - **唯一索引**
- `idx_rating_summaries_updated_at` (updated_at)
- `idx_object_type_id` (object_type, object_id) - **新增唯一索引**

## 功能验证

### 测试用例
1. ✅ 新增字段添加成功
2. ✅ 索引创建成功
3. ✅ 现有数据迁移成功
4. ✅ 新字段默认值设置正确
5. ✅ 复合索引查询功能正常
6. ✅ 向后兼容性保持

### 测试数据
```sql
-- 测试插入新闻评论
INSERT INTO comment_service.comment_service_comments 
(object_type, object_id, course_id, user_id, parent_id, content, rating, depth, created_at, updated_at) 
VALUES 
('news', 123, 0, 1, 0, '测试新闻评论', 4.5, 0, NOW(), NOW());

-- 测试插入文章评论
INSERT INTO comment_service.comment_service_comments 
(object_type, object_id, course_id, user_id, parent_id, content, rating, depth, created_at, updated_at) 
VALUES 
('article', 456, 0, 1, 0, '测试文章评论', 5.0, 0, NOW(), NOW());
```

## 注意事项

1. **向后兼容性**: 所有原有的课程评论功能完全保持兼容
2. **数据完整性**: 现有数据已自动迁移，无需手动处理
3. **性能优化**: 新增的复合索引确保查询性能
4. **默认值**: object_type默认为'course'，object_id默认为0
5. **唯一性约束**: 评分汇总表的object_type+object_id组合具有唯一性约束

## 后续操作

1. **重启评论服务**: 确保新代码加载新的字段支持
2. **功能测试**: 使用提供的测试脚本验证新功能
3. **监控观察**: 观察新功能在生产环境中的表现
4. **性能监控**: 关注新增索引对查询性能的影响

## 回滚方案

如需回滚，可执行以下SQL：
```sql
-- 删除新增字段和索引
ALTER TABLE comment_service.comment_service_comments 
DROP INDEX idx_object_type_id,
DROP COLUMN object_id,
DROP COLUMN object_type;

ALTER TABLE comment_service.comment_service_rating_summaries 
DROP INDEX idx_object_type_id,
DROP COLUMN object_id,
DROP COLUMN object_type;
```

**注意**: 回滚将丢失通用对象评论功能，但不会影响原有的课程评论功能。
