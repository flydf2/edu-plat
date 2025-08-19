# 日程服务数据库设计文档

## 数据库结构概述

日程服务采用MySQL关系型数据库，使用InnoDB引擎和utf8mb4字符集，确保数据完整性和国际化支持。

## 表结构设计

### 1. 日程表 (reminders)

**表名**: `reminders`

**字段说明**:

| 字段名 | 类型 | 约束 | 描述 |
|--------|------|------|------|
| `id` | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 日程唯一标识 |
| `title` | VARCHAR(255) | NOT NULL | 日程标题 |
| `description` | TEXT | NULL | 日程描述 |
| `start_time` | DATETIME | NOT NULL | 开始时间 |
| `end_time` | DATETIME | NOT NULL | 结束时间 |
| `all_day` | BOOLEAN | DEFAULT FALSE | 是否全天日程 |
| `repeat_type` | ENUM | DEFAULT 'none' | 重复类型: none, daily, weekly, monthly, yearly |
| `repeat_interval` | INT | DEFAULT 1 | 重复间隔 |
| `repeat_end_date` | DATE | NULL | 重复结束日期 |
| `reminder_time` | DATETIME | NULL | 提醒时间 |
| `reminder_type` | ENUM | DEFAULT 'push' | 提醒类型: push, email, sms |
| `status` | ENUM | DEFAULT 'active' | 状态: active, completed, cancelled |
| `created_by` | BIGINT | NOT NULL | 创建者ID |
| `location` | VARCHAR(255) | NULL | 地点 |
| `color` | VARCHAR(7) | NULL | 颜色代码(十六进制) |
| `priority` | ENUM | DEFAULT 'medium' | 优先级: low, medium, high, urgent |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| `updated_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 更新时间 |

**索引设计**:
- PRIMARY KEY (`id`)
- INDEX `idx_start_time` (`start_time`)
- INDEX `idx_end_time` (`end_time`)
- INDEX `idx_created_by` (`created_by`)
- INDEX `idx_status` (`status`)
- INDEX `idx_priority` (`priority`)
- INDEX `idx_repeat_type` (`repeat_type`)
- INDEX `idx_created_at` (`created_at`)

### 2. 日程参与者表 (reminder_participants)

**表名**: `reminder_participants`

**字段说明**:

| 字段名 | 类型 | 约束 | 描述 |
|--------|------|------|------|
| `id` | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 参与者记录唯一标识 |
| `reminder_id` | BIGINT | NOT NULL | 关联的日程ID |
| `user_id` | BIGINT | NOT NULL | 参与者用户ID |
| `role` | ENUM | DEFAULT 'attendee' | 角色: organizer, attendee, optional |
| `status` | ENUM | DEFAULT 'pending' | 状态: pending, accepted, declined, tentative |
| `response_note` | TEXT | NULL | 回复备注 |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| `updated_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 更新时间 |

**约束和索引**:
- PRIMARY KEY (`id`)
- UNIQUE KEY `uk_reminder_user` (`reminder_id`, `user_id`)
- FOREIGN KEY `fk_reminder` (`reminder_id`) REFERENCES `reminders` (`id`) ON DELETE CASCADE
- INDEX `idx_user_id` (`user_id`)
- INDEX `idx_status` (`status`)
- INDEX `idx_role` (`role`)

### 3. 日程附件表 (reminder_attachments)

**表名**: `reminder_attachments`

**字段说明**:

| 字段名 | 类型 | 约束 | 描述 |
|--------|------|------|------|
| `id` | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 附件唯一标识 |
| `reminder_id` | BIGINT | NOT NULL | 关联的日程ID |
| `file_name` | VARCHAR(255) | NOT NULL | 文件名 |
| `file_url` | VARCHAR(500) | NOT NULL | 文件URL |
| `file_size` | BIGINT | NULL | 文件大小(字节) |
| `file_type` | VARCHAR(100) | NULL | 文件类型(MIME类型) |
| `uploaded_by` | BIGINT | NOT NULL | 上传者用户ID |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |

**约束和索引**:
- PRIMARY KEY (`id`)
- FOREIGN KEY `fk_reminder_attachment` (`reminder_id`) REFERENCES `reminders` (`id`) ON DELETE CASCADE
- INDEX `idx_reminder_id` (`reminder_id`)
- INDEX `idx_uploaded_by` (`uploaded_by`)

### 4. 日程例外表 (reminder_exceptions)

**表名**: `reminder_exceptions`

**字段说明**:

| 字段名 | 类型 | 约束 | 描述 |
|--------|------|------|------|
| `id` | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 例外记录唯一标识 |
| `reminder_id` | BIGINT | NOT NULL | 关联的日程ID |
| `exception_date` | DATE | NOT NULL | 例外日期 |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |

**约束和索引**:
- PRIMARY KEY (`id`)
- UNIQUE KEY `uk_reminder_date` (`reminder_id`, `exception_date`)
- FOREIGN KEY `fk_reminder_exception` (`reminder_id`) REFERENCES `reminders` (`id`) ON DELETE CASCADE
- INDEX `idx_exception_date` (`exception_date`)

## 数据库关系图

```
reminders (1)
    ├── reminder_participants (N)
    │   └── user_id → users.id
    ├── reminder_attachments (N)
    │   └── uploaded_by → users.id
    └── reminder_exceptions (N)
```

## 性能优化

### 索引策略
1. **时间范围查询优化**: 在start_time和end_time字段上建立索引，支持快速的时间范围查询
2. **用户相关查询优化**: 在created_by字段上建立索引，支持用户日程的快速查询
3. **状态过滤优化**: 在status字段上建立索引，支持按状态快速过滤
4. **参与者查询优化**: 在user_id字段上建立索引，支持用户参与的日程快速查询

### 分区策略
当数据量增长到一定规模时，可考虑按以下方式分区：
- 按时间分区：按月份或年份对reminders表进行分区
- 按用户分区：按用户ID进行哈希分区

## 数据完整性

### 外键约束
- 所有关联到reminders表的记录都会级联删除，确保数据一致性
- 参与者和附件记录与日程记录的生命周期保持一致

### 唯一性约束
- reminder_participants表中(reminder_id, user_id)组合唯一，防止重复添加参与者
- reminder_exceptions表中(reminder_id, exception_date)组合唯一，防止重复添加例外日期

## 备份策略

### 定期备份
- 每日全量备份：凌晨2点执行全库备份
- 每小时增量备份：记录binlog变化

### 备份验证
- 每周验证备份文件完整性
- 每月进行恢复测试

## 监控指标

### 性能监控
- 查询响应时间：重点监控时间范围查询
- 慢查询日志：定期分析并优化
- 索引使用率：监控索引效果

### 业务监控
- 日程创建频率
- 参与者响应率
- 附件上传成功率

## 扩展设计

### 未来可能的扩展
1. **标签系统**: 添加reminder_tags表支持多标签
2. **评论系统**: 添加reminder_comments表支持日程讨论
3. **共享日历**: 添加calendar_shares表支持日历共享
4. **提醒规则**: 添加reminder_rules表支持复杂提醒规则

### 数据迁移策略
- 使用版本控制管理数据库schema变更
- 提供向后兼容的数据迁移脚本
- 支持零停机时间的在线迁移

## SQL示例

### 创建表的完整SQL
```sql
CREATE TABLE reminders (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    start_time DATETIME NOT NULL,
    end_time DATETIME NOT NULL,
    all_day BOOLEAN DEFAULT FALSE,
    repeat_type ENUM('none', 'daily', 'weekly', 'monthly', 'yearly') DEFAULT 'none',
    repeat_interval INT DEFAULT 1,
    repeat_end_date DATE,
    reminder_time DATETIME,
    reminder_type ENUM('push', 'email', 'sms') DEFAULT 'push',
    status ENUM('active', 'completed', 'cancelled') DEFAULT 'active',
    created_by BIGINT NOT NULL,
    location VARCHAR(255),
    color VARCHAR(7),
    priority ENUM('low', 'medium', 'high', 'urgent') DEFAULT 'medium',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_start_time (start_time),
    INDEX idx_end_time (end_time),
    INDEX idx_created_by (created_by),
    INDEX idx_status (status),
    INDEX idx_priority (priority),
    INDEX idx_repeat_type (repeat_type),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE reminder_participants (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    reminder_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    role ENUM('organizer', 'attendee', 'optional') DEFAULT 'attendee',
    status ENUM('pending', 'accepted', 'declined', 'tentative') DEFAULT 'pending',
    response_note TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_reminder_user (reminder_id, user_id),
    FOREIGN KEY fk_reminder (reminder_id) REFERENCES reminders(id) ON DELETE CASCADE,
    INDEX idx_user_id (user_id),
    INDEX idx_status (status),
    INDEX idx_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE reminder_attachments (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    reminder_id BIGINT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_url VARCHAR(500) NOT NULL,
    file_size BIGINT,
    file_type VARCHAR(100),
    uploaded_by BIGINT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY fk_reminder_attachment (reminder_id) REFERENCES reminders(id) ON DELETE CASCADE,
    INDEX idx_reminder_id (reminder_id),
    INDEX idx_uploaded_by (uploaded_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE reminder_exceptions (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    reminder_id BIGINT NOT NULL,
    exception_date DATE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_reminder_date (reminder_id, exception_date),
    FOREIGN KEY fk_reminder_exception (reminder_id) REFERENCES reminders(id) ON DELETE CASCADE,
    INDEX idx_exception_date (exception_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```