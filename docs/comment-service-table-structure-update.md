# Comment-Service 表结构更新记录

## 修改概述
根据 `/services/comment-service/internal/model/comment.go` 中的结构体定义，更新 comment_service.comments 表结构以匹配代码模型。

## 修改内容

### 1. 新增字段
- **parent_id**: BIGINT UNSIGNED NOT NULL DEFAULT 0
  - 用途：父评论ID，0表示主评论
  - 位置：在user_id字段之后添加
  - 索引：添加idx_parent_id索引

### 2. 新增约束
- **rating字段约束**: CHECK (rating >= 0 AND rating <= 5)
  - 用途：确保评分在0-5分范围内

### 3. 索引更新
- 新增索引：idx_parent_id (parent_id)
- 现有索引保持不变：
  - PRIMARY (id)
  - idx_course_id (course_id)
  - idx_user_id (user_id)
  - idx_comments_created_at (created_at)
  - idx_comments_deleted_at (deleted_at)

## 执行SQL语句

```sql
-- 添加parent_id字段和索引
ALTER TABLE comment_service.comments 
ADD COLUMN parent_id BIGINT UNSIGNED NOT NULL DEFAULT 0 AFTER user_id,
ADD INDEX idx_parent_id (parent_id);

-- 添加rating字段检查约束
ALTER TABLE comment_service.comments 
ADD CONSTRAINT chk_rating_range CHECK (rating >= 0 AND rating <= 5);
```

## 验证结果
表结构现在与Go结构体完全匹配：
- 包含parent_id字段用于支持多级评论
- 包含rating范围约束
- 所有字段类型和约束与代码定义一致

## 更新时间
2025年1月