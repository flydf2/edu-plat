# course_service 数据库结构文档

## 概述
本文档记录了course_service数据库中所有表的结构信息，包括字段定义、数据类型、约束条件等。

## 表结构

### 1. courses 表
| 字段名 | 类型 | 可为空 | 默认值 | 键 | 额外信息 |
|--------|------|--------|--------|----|----------|
| id | bigint | NO | null | PRI | auto_increment |
| title | varchar(255) | NO | null |  |  |
| description | text | YES | null |  |  |
| cover_image | varchar(255) | YES | null |  |  |
| price | decimal(10,2) | YES | null |  |  |
| original_price | decimal(10,2) | YES | null |  |  |
| category_id | bigint | YES | null | MUL |  |
| teacher_id | bigint | YES | null | MUL |  |
| level | varchar(50) | YES | null |  |  |
| duration | bigint | YES | null |  |  |
| status | enum('draft','published','archived') | YES | null | MUL |  |
| start_date | datetime(3) | YES | null | MUL |  |
| end_date | datetime(3) | YES | null | MUL |  |
| created_at | datetime(3) | YES | null |  |  |
| updated_at | datetime(3) | YES | null |  |  |
| deleted_at | datetime(3) | YES | null | MUL |  |

### 2. chapters 表
| 字段名 | 类型 | 可为空 | 默认值 | 键 | 额外信息 |
|--------|------|--------|--------|----|----------|
| id | bigint | NO | null | PRI | auto_increment |
| course_id | bigint | YES | null | MUL |  |
| title | varchar(255) | NO | null |  |  |
| description | text | YES | null |  |  |
| sort_order | bigint | YES | null | MUL |  |
| created_at | datetime(3) | YES | null |  |  |
| updated_at | datetime(3) | YES | null |  |  |
| deleted_at | datetime(3) | YES | null | MUL |  |

### 3. enrollments 表
| 字段名 | 类型 | 可为空 | 默认值 | 键 | 额外信息 |
|--------|------|--------|--------|----|----------|
| id | bigint | NO | null | PRI | auto_increment |
| user_id | bigint | YES | null | MUL |  |
| course_id | bigint | YES | null | MUL |  |
| order_id | bigint | YES | null | MUL |  |
| status | enum('active','expired','refunded') | YES | null | MUL |  |
| expires_at | datetime(3) | YES | null | MUL |  |
| created_at | datetime(3) | YES | null |  |  |
| updated_at | datetime(3) | YES | null |  |  |
| deleted_at | datetime(3) | YES | null | MUL |  |

### 4. lessons 表
| 字段名 | 类型 | 可为空 | 默认值 | 键 | 额外信息 |
|--------|------|--------|--------|----|----------|
| id | bigint | NO | null | PRI | auto_increment |
| chapter_id | bigint | YES | null | MUL |  |
| title | varchar(255) | NO | null |  |  |
| description | text | YES | null |  |  |
| video_url | varchar(255) | YES | null |  |  |
| duration | bigint | YES | null |  |  |
| sort_order | bigint | YES | null | MUL |  |
| is_free | tinyint(1) | YES | 0 |  |  |
| created_at | datetime(3) | YES | null |  |  |
| updated_at | datetime(3) | YES | null |  |  |
| deleted_at | datetime(3) | YES | null | MUL |  |

## 表关系
- courses 表与 chapters 表通过 course_id 关联
- chapters 表与 lessons 表通过 chapter_id 关联
- courses 表与 enrollments 表通过 course_id 关联

## 更新记录
- 文档创建日期: 2023-10-25