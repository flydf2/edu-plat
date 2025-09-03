# 数据库迁移说明

## 概述
本目录包含etinstitu-service的数据库迁移文件，用于数据库结构的版本管理和升级。

## 迁移文件列表

### 001_add_enrollment_count.sql
- **创建时间**: 2024-12-19
- **描述**: 为课程表添加报名人数字段，优化地理位置查询索引
- **变更内容**:
  1. 为 `etinstitu_service_courses` 表添加 `enrollment_count` 字段
  2. 创建 `enrollment_count` 字段的索引
  3. 为 `etinstitu_service_institutions` 表添加地理位置复合索引

## 执行迁移

### 方法1: 手动执行SQL
```bash
# 连接到MySQL数据库
mysql -u root -p etinstitu_service

# 执行迁移文件
source migrations/001_add_enrollment_count.sql;
```

### 方法2: 使用MySQL命令行
```bash
mysql -u root -p etinstitu_service < migrations/001_add_enrollment_count.sql
```

### 方法3: 在Go代码中执行
```go
// 在服务启动时执行迁移
func (s *Server) runMigrations() error {
    // 读取迁移文件
    migrationSQL, err := os.ReadFile("migrations/001_add_enrollment_count.sql")
    if err != nil {
        return err
    }
    
    // 执行迁移
    return s.db.Exec(string(migrationSQL)).Error
}
```

## 验证迁移

### 检查字段是否添加成功
```sql
-- 检查课程表的报名人数字段
SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_DEFAULT, COLUMN_COMMENT 
FROM INFORMATION_SCHEMA.COLUMNS 
WHERE TABLE_SCHEMA = 'etinstitu_service' 
  AND TABLE_NAME = 'etinstitu_service_courses' 
  AND COLUMN_NAME = 'enrollment_count';

-- 检查索引是否创建成功
SHOW INDEX FROM etinstitu_service_courses WHERE Key_name = 'idx_enrollment_count';
SHOW INDEX FROM etinstitu_service_institutions WHERE Key_name = 'idx_location_status';
```

### 测试新字段功能
```sql
-- 插入测试数据
INSERT INTO etinstitu_service_courses (name, institution_id, description, cover_image, price, subject, type, duration, lesson_hours, difficulty, teaching_method, max_students, enrollment_count) 
VALUES ('测试课程', 1, '测试描述', 'test.jpg', 100.00, '数学', 'training', 60, 10, 'beginner', 'online', 30, 15);

-- 查询验证
SELECT id, name, enrollment_count FROM etinstitu_service_courses WHERE name = '测试课程';
```

## 回滚迁移

如果需要回滚迁移，可以执行以下SQL：

```sql
-- 删除索引
DROP INDEX idx_enrollment_count ON etinstitu_service_courses;
DROP INDEX idx_location_status ON etinstitu_service_institutions;

-- 删除字段
ALTER TABLE etinstitu_service_courses DROP COLUMN enrollment_count;
```

## 注意事项

1. **备份数据**: 执行迁移前请备份数据库
2. **测试环境**: 建议先在测试环境执行迁移
3. **版本兼容**: 确保MySQL版本支持JSON字段类型（5.7+）
4. **权限要求**: 执行迁移需要ALTER和CREATE权限

## 迁移历史

| 版本 | 文件名 | 描述 | 状态 |
|------|--------|------|------|
| 001 | 001_add_enrollment_count.sql | 添加报名人数字段和地理位置索引 | 待执行 |

## 联系信息

如有问题，请联系开发团队或查看项目文档。
