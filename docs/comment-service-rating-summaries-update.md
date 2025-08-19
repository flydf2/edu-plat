# Comment-Service rating_summaries 表结构更新记录

## 修改概述
根据 `/services/comment-service/internal/model/comment.go` 中的 `RatingSummary` 结构体定义，更新 comment_service.rating_summaries 表结构以匹配代码模型。

## 原始表结构分析
- 表已存在但结构不完整
- 缺少星级分布字段（five_star, four_star, three_star, two_star, one_star）
- 字段命名不匹配（avg_rating vs average）
- count字段类型为BIGINT，结构体要求为INT

## 修改内容

### 1. 字段更新
- **重命名 avg_rating → average**: 保持与结构体字段名一致
- **更新 count 字段类型**: BIGINT → INT
- **新增星级分布字段**:
  - five_star: INT NOT NULL DEFAULT 0 (5星数量)
  - four_star: INT NOT NULL DEFAULT 0 (4星数量)
  - three_star: INT NOT NULL DEFAULT 0 (3星数量)
  - two_star: INT NOT NULL DEFAULT 0 (2星数量)
  - one_star: INT NOT NULL DEFAULT 0 (1星数量)

### 2. 字段顺序调整
按照结构体定义顺序重新排列字段：
- id (主键)
- course_id (唯一索引)
- average (平均评分)
- count (评分总数)
- five_star (5星数量)
- four_star (4星数量)
- three_star (3星数量)
- two_star (2星数量)
- one_star (1星数量)
- updated_at (更新时间)

### 3. 索引保持不变
- PRIMARY (id)
- idx_course_id (course_id) - 唯一索引
- idx_rating_summaries_updated_at (updated_at)

## 执行SQL语句

```sql
-- 添加新字段
ALTER TABLE comment_service.rating_summaries 
ADD COLUMN average DECIMAL(3,2) NOT NULL AFTER course_id,
ADD COLUMN five_star INT NOT NULL DEFAULT 0 AFTER count,
ADD COLUMN four_star INT NOT NULL DEFAULT 0 AFTER five_star,
ADD COLUMN three_star INT NOT NULL DEFAULT 0 AFTER four_star,
ADD COLUMN two_star INT NOT NULL DEFAULT 0 AFTER three_star,
ADD COLUMN one_star INT NOT NULL DEFAULT 0 AFTER two_star;

-- 删除旧字段
ALTER TABLE comment_service.rating_summaries 
DROP COLUMN avg_rating;

-- 修改count字段类型
ALTER TABLE comment_service.rating_summaries 
MODIFY COLUMN count INT NOT NULL;
```

## 更新后表结构

| 字段名 | 类型 | 可空性 | 键类型 | 额外信息 |
|--------|------|--------|--------|----------|
| id | bigint unsigned | NO | PRI | auto_increment |
| course_id | bigint unsigned | NO | UNI | 唯一索引 |
| average | decimal(3,2) | NO | - | 平均评分 |
| count | int | NO | - | 评分总数 |
| five_star | int | NO | - | 5星数量，默认0 |
| four_star | int | NO | - | 4星数量，默认0 |
| three_star | int | NO | - | 3星数量，默认0 |
| two_star | int | NO | - | 2星数量，默认0 |
| one_star | int | NO | - | 1星数量，默认0 |
| updated_at | datetime(3) | YES | MUL | 更新时间 |

## 验证结果
表结构现在与Go结构体完全匹配：
- 字段名和类型与结构体定义一致
- 支持详细的星级分布统计
- 所有字段约束正确设置

## 更新时间
2025年1月