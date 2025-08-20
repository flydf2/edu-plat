# Trace Service 数据库表创建记录

## 概述

本次修改为 trace-service 创建了完整的数据库表结构，支持链路追踪功能的数据存储和查询。

## 修改时间

2024年12月21日

## 数据库信息

- **数据库名称**: `trace_service`
- **字符集**: `utf8mb4`
- **排序规则**: `utf8mb4_unicode_ci`
- **存储引擎**: `InnoDB`

## 创建的表结构

### 1. 追踪表 (`trace_service_tracetraces`)

存储追踪的基本信息，每个追踪包含一个根跨度。

```sql
CREATE TABLE `trace_service_tracetraces` (
  `trace_id` varchar(32) NOT NULL COMMENT '追踪ID',
  `root_span_id` varchar(16) NOT NULL COMMENT '根跨度ID',
  `service_name` varchar(100) NOT NULL COMMENT '服务名称',
  `operation_name` varchar(200) NOT NULL COMMENT '操作名称',
  `start_time` bigint NOT NULL COMMENT '开始时间',
  `end_time` bigint DEFAULT 0 COMMENT '结束时间',
  `duration` bigint DEFAULT 0 COMMENT '持续时间',
  `status` enum('running','success','error','timeout') DEFAULT 'running' COMMENT '状态',
  `error_message` text COMMENT '错误信息',
  `tags` json DEFAULT NULL COMMENT '标签',
  `created_at` timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`trace_id`),
  KEY `idx_service_time` (`service_name`, `start_time`),
  KEY `idx_duration` (`duration`),
  KEY `idx_status_time` (`status`, `start_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='追踪表';
```

**字段说明**:
- `trace_id`: 追踪的唯一标识符（32位字符串）
- `root_span_id`: 根跨度的ID（16位字符串）
- `service_name`: 发起追踪的服务名称
- `operation_name`: 操作名称，描述追踪的业务操作
- `start_time`: 追踪开始时间（纳秒级时间戳）
- `end_time`: 追踪结束时间（纳秒级时间戳）
- `duration`: 追踪持续时间（纳秒）
- `status`: 追踪状态（运行中/成功/错误/超时）
- `error_message`: 错误信息（如果有）
- `tags`: 追踪标签（JSON格式）
- `created_at`: 记录创建时间
- `updated_at`: 记录更新时间

**索引说明**:
- 主键索引：`trace_id`
- 复合索引：`idx_service_time` (service_name, start_time)
- 单列索引：`idx_duration` (duration)
- 复合索引：`idx_status_time` (status, start_time)

### 2. 跨度表 (`trace_service_spans`)

存储追踪中的各个跨度信息，支持父子关系。

```sql
CREATE TABLE `trace_service_spans` (
  `span_id` varchar(16) NOT NULL COMMENT '跨度ID',
  `trace_id` varchar(32) NOT NULL COMMENT '追踪ID',
  `parent_span_id` varchar(16) DEFAULT NULL COMMENT '父跨度ID',
  `service_name` varchar(100) NOT NULL COMMENT '服务名称',
  `operation_name` varchar(200) NOT NULL COMMENT '操作名称',
  `start_time` bigint NOT NULL COMMENT '开始时间',
  `end_time` bigint DEFAULT 0 COMMENT '结束时间',
  `duration` bigint DEFAULT 0 COMMENT '持续时间',
  `status` enum('running','success','error','timeout') DEFAULT 'running' COMMENT '状态',
  `error_message` text COMMENT '错误信息',
  `tags` json DEFAULT NULL COMMENT '标签',
  `logs` json DEFAULT NULL COMMENT '日志',
  `created_at` timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`span_id`),
  KEY `idx_trace_id` (`trace_id`),
  KEY `idx_parent_span` (`parent_span_id`),
  KEY `idx_service_operation` (`service_name`, `operation_name`),
  KEY `idx_start_time` (`start_time`),
  CONSTRAINT `fk_spans_trace` FOREIGN KEY (`trace_id`) REFERENCES `trace_service_tracetraces` (`trace_id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_spans_parent` FOREIGN KEY (`parent_span_id`) REFERENCES `trace_service_spans` (`span_id`) ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='跨度表';
```

**字段说明**:
- `span_id`: 跨度的唯一标识符（16位字符串）
- `trace_id`: 所属追踪的ID（外键）
- `parent_span_id`: 父跨度的ID（支持层级关系）
- `service_name`: 执行跨度的服务名称
- `operation_name`: 跨度操作名称
- `start_time`: 跨度开始时间（纳秒级时间戳）
- `end_time`: 跨度结束时间（纳秒级时间戳）
- `duration`: 跨度持续时间（纳秒）
- `status`: 跨度状态
- `error_message`: 错误信息
- `tags`: 跨度标签（JSON格式）
- `logs`: 跨度日志（JSON格式）
- `created_at`: 记录创建时间
- `updated_at`: 记录更新时间

**索引说明**:
- 主键索引：`span_id`
- 外键索引：`idx_trace_id` (trace_id)
- 外键索引：`idx_parent_span` (parent_span_id)
- 复合索引：`idx_service_operation` (service_name, operation_name)
- 单列索引：`idx_start_time` (start_time)

**外键约束**:
- `fk_spans_trace`: 关联追踪表，级联删除
- `fk_spans_parent`: 关联父跨度，删除时设为NULL

### 3. 跨度事件表 (`trace_service_span_events`)

存储跨度执行过程中的事件信息。

```sql
CREATE TABLE `trace_service_span_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '事件ID',
  `span_id` varchar(16) NOT NULL COMMENT '跨度ID',
  `trace_id` varchar(32) NOT NULL COMMENT '追踪ID',
  `event_time` bigint NOT NULL COMMENT '事件时间',
  `event_name` varchar(200) NOT NULL COMMENT '事件名称',
  `event_data` json DEFAULT NULL COMMENT '事件数据',
  `created_at` timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_span_time` (`span_id`, `event_time`),
  KEY `idx_trace_time` (`trace_id`, `event_time`),
  CONSTRAINT `fk_events_span` FOREIGN KEY (`span_id`) REFERENCES `trace_service_spans` (`span_id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_events_trace` FOREIGN KEY (`trace_id`) REFERENCES `trace_service_tracetraces` (`trace_id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='跨度事件表';
```

**字段说明**:
- `id`: 事件自增ID
- `span_id`: 所属跨度的ID（外键）
- `trace_id`: 所属追踪的ID（外键）
- `event_time`: 事件发生时间（纳秒级时间戳）
- `event_name`: 事件名称
- `event_data`: 事件数据（JSON格式）
- `created_at`: 记录创建时间

**索引说明**:
- 主键索引：`id` (自增)
- 复合索引：`idx_span_time` (span_id, event_time)
- 复合索引：`idx_trace_time` (trace_id, event_time)

**外键约束**:
- `fk_events_span`: 关联跨度表，级联删除
- `fk_events_trace`: 关联追踪表，级联删除

## 表关系设计

### 1. 一对多关系

- **追踪 → 跨度**: 一个追踪包含多个跨度
- **跨度 → 事件**: 一个跨度包含多个事件

### 2. 自引用关系

- **跨度 → 父跨度**: 支持跨度的层级结构

### 3. 级联删除策略

- 删除追踪时，级联删除所有相关跨度和事件
- 删除跨度时，级联删除所有相关事件
- 删除父跨度时，子跨度的parent_span_id设为NULL

## 性能优化设计

### 1. 索引策略

- **复合索引**: 针对常用查询组合创建复合索引
- **时间索引**: 支持按时间范围查询
- **状态索引**: 支持按状态筛选
- **服务索引**: 支持按服务名称查询

### 2. 数据类型优化

- **时间字段**: 使用bigint存储纳秒级时间戳，支持精确时间计算
- **JSON字段**: 使用JSON类型存储标签和日志，支持灵活的数据结构
- **字符串长度**: 根据实际需求设置合理的字段长度

### 3. 存储引擎选择

- 使用InnoDB引擎，支持事务和外键约束
- 支持行级锁，提高并发性能
- 支持崩溃恢复，保证数据一致性

## 使用示例

### 1. 查询特定服务的追踪

```sql
SELECT * FROM trace_service_tracetraces 
WHERE service_name = 'gateway-service' 
AND start_time >= 1640995200000000 
ORDER BY start_time DESC;
```

### 2. 查询追踪的完整链路

```sql
SELECT t.*, s.*, e.*
FROM trace_service_tracetraces t
LEFT JOIN trace_service_spans s ON t.trace_id = s.trace_id
LEFT JOIN trace_service_span_events e ON s.span_id = e.span_id
WHERE t.trace_id = 'trace_001'
ORDER BY s.start_time, e.event_time;
```

### 3. 统计服务性能

```sql
SELECT 
    service_name,
    COUNT(*) as total_traces,
    AVG(duration) as avg_duration,
    SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_count
FROM trace_service_tracetraces
WHERE start_time >= 1640995200000000
GROUP BY service_name;
```

## 维护建议

### 1. 数据清理

- 定期清理过期的追踪数据
- 根据业务需求设置数据保留策略
- 监控表大小和查询性能

### 2. 性能监控

- 监控索引使用情况
- 分析慢查询日志
- 定期更新表统计信息

### 3. 备份策略

- 定期备份数据库
- 测试恢复流程
- 监控备份完整性

## 总结

本次创建的数据库表结构完全符合trace-service的模型定义，提供了：

1. **完整的数据模型**: 支持追踪、跨度、事件的完整存储
2. **高效的查询性能**: 通过合理的索引设计支持各种查询需求
3. **数据完整性**: 通过外键约束保证数据一致性
4. **扩展性**: 支持JSON字段存储灵活的数据结构
5. **维护性**: 提供完整的表结构和索引信息

这些表结构为trace-service提供了强大的数据存储基础，支持复杂的链路追踪查询和分析需求。
